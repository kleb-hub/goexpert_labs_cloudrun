package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"strings"
)

type Endereco struct {
	Cep        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Cidade     string `json:"cidade"`
	Estado     string `json:"estado"`
}

type ViaCEP struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
	Erro        string `json:"erro"`
}

type OpenMeteoGeo struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"results"`
}

type Coordenadas struct {
	Latitude  float64
	Longitude float64
}

type OpenMeteoForecast struct {
	Current struct {
		Time          string  `json:"time"`
		Temperature2m float64 `json:"temperature_2m"`
	} `json:"current"`
}

type Temperatura struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func main() {
	log.Println("Iniciando servidor na porta 8080...")
	http.HandleFunc("/cep/", consultaCEP)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

var ErrCEPInexistente = errors.New("cep inexistente")

func consultaCEP(w http.ResponseWriter, r *http.Request) {

	cep := strings.TrimPrefix(r.URL.Path, "/cep/")
	cep = strings.ReplaceAll(cep, "-", "")

	if len(cep) != 8 || !somenteDigitos(cep) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	endereco, err := Consume_ViaCEP(cep)
	if err != nil {
		if errors.Is(err, ErrCEPInexistente) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
		} else {
			fmt.Fprintf(os.Stderr, "Houve um erro ao consultar o CEP %s: %v\n", cep, err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	temperatura := Consume_OpenMeteo(endereco.Cidade, endereco.Estado)

	resposta := Temperatura{
		TempC: arredondar2(temperatura),
		TempF: arredondar2(CelsiusToFahrenheit(temperatura)),
		TempK: arredondar2(CelsiusToKelvin(temperatura)),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resposta)
}

func somenteDigitos(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func Consume_ViaCEP(cep_entrada string) (Endereco, error) {

	req, err := http.Get("http://viacep.com.br/ws/" + cep_entrada + "/json/")
	if err != nil {
		return Endereco{}, err
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		return Endereco{}, err
	}

	var data ViaCEP
	err = json.Unmarshal(res, &data)
	if err != nil {
		return Endereco{}, err
	}

	if data.Erro == "true" {
		return Endereco{}, ErrCEPInexistente
	}

	endereco := Endereco{
		Cep:        data.Cep,
		Logradouro: data.Logradouro,
		Bairro:     data.Bairro,
		Cidade:     data.Localidade,
		Estado:     data.Uf,
	}
	return endereco, nil
}

func CelsiusToFahrenheit(celsius float64) float64 {
	return celsius*1.8 + 32
}

func CelsiusToKelvin(celsius float64) float64 {
	return celsius + 273
}

func arredondar2(v float64) float64 {
	return math.Round(v*100) / 100
}

func Consume_OpenMeteo(cidade, estado string) float64 {

	geo, err := BuscarCoordenadas(cidade, estado)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao obter as coordenadas da cidade %s/%s: %v\n", cidade, estado, err)
		return 0
	}

	temperatura, err := BuscarTemperatura(geo.Latitude, geo.Longitude)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Houve um erro ao obter a temperatura da cidade %s/%s: %v\n", cidade, estado, err)
		return 0
	}
	return temperatura
}

func BuscarCoordenadas(cidade, estado string) (Coordenadas, error) {

	var resultado Coordenadas

	req, err := http.Get("https://geocoding-api.open-meteo.com/v1/search?name=" + url.QueryEscape(cidade) + "&count=1&language=pt&format=json&countryCode=BR")
	if err != nil {
		return resultado, err
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		return resultado, err
	}

	var geo OpenMeteoGeo
	err = json.Unmarshal(res, &geo)
	if err != nil {
		return resultado, err
	}

	if len(geo.Results) == 0 {
		return resultado, fmt.Errorf("cidade %s/%s não encontrada", cidade, estado)
	}

	resultado.Latitude = geo.Results[0].Latitude
	resultado.Longitude = geo.Results[0].Longitude
	return resultado, nil
}

func BuscarTemperatura(latitude, longitude float64) (float64, error) {

	req, err := http.Get(fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&current=temperature_2m", latitude, longitude))
	if err != nil {
		return 0, err
	}
	defer req.Body.Close()

	res, err := io.ReadAll(req.Body)
	if err != nil {
		return 0, err
	}

	var forecast OpenMeteoForecast
	err = json.Unmarshal(res, &forecast)
	if err != nil {
		return 0, err
	}

	return forecast.Current.Temperature2m, nil
}

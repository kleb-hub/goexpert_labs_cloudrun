package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCelsiusToFahrenheit(t *testing.T) {
	casos := []struct {
		celsius    float64
		fahrenheit float64
	}{
		{0, 32},
		{100, 212},
		{28.5, 83.3},
		{-40, -40},
		{37, 98.6},
	}

	for _, c := range casos {
		obtido := CelsiusToFahrenheit(c.celsius)
		if math.Abs(obtido-c.fahrenheit) > 0.001 {
			t.Errorf("CelsiusToFahrenheit(%v) = %v, esperado %v", c.celsius, obtido, c.fahrenheit)
		}
	}
}

func TestCelsiusToKelvin(t *testing.T) {
	casos := []struct {
		celsius float64
		kelvin  float64
	}{
		{0, 273},
		{100, 373},
		{28.5, 301.5},
		{-273, 0},
	}

	for _, c := range casos {
		obtido := CelsiusToKelvin(c.celsius)
		if math.Abs(obtido-c.kelvin) > 0.001 {
			t.Errorf("CelsiusToKelvin(%v) = %v, esperado %v", c.celsius, obtido, c.kelvin)
		}
	}
}

func TestSomenteDigitos(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado bool
	}{
		{"12345678", true},
		{"", true},
		{"1234567a", false},
		{"1234567 ", false},
		{"123-4567", false},
	}

	for _, c := range casos {
		if obtido := somenteDigitos(c.entrada); obtido != c.esperado {
			t.Errorf("somenteDigitos(%q) = %v, esperado %v", c.entrada, obtido, c.esperado)
		}
	}
}

func TestConsultaCEP_CEPInvalido(t *testing.T) {
	cepsInvalidos := []string{
		"123",       // menos de 8 dígitos
		"123456789", // mais de 8 dígitos
		"1234567a",  // caractere inválido
		"abcdefgh",  // sem dígitos
		"1234-678",  // hífen removido resulta em 7 dígitos
	}

	for _, cep := range cepsInvalidos {
		req := httptest.NewRequest(http.MethodGet, "/cep/"+cep, nil)
		rec := httptest.NewRecorder()

		consultaCEP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Errorf("CEP %q: status = %d, esperado %d", cep, rec.Code, http.StatusUnprocessableEntity)
		}
		if body := strings.TrimSpace(rec.Body.String()); body != "invalid zipcode" {
			t.Errorf("CEP %q: body = %q, esperado %q", cep, body, "invalid zipcode")
		}
	}
}

func TestConsultaCEP_CEPInexistente(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/cep/20202020", nil)
	rec := httptest.NewRecorder()

	consultaCEP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, esperado %d", rec.Code, http.StatusNotFound)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != "can not find zipcode" {
		t.Errorf("body = %q, esperado %q", body, "can not find zipcode")
	}
}

func TestConsultaCEP_CEPValido(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/cep/01310100", nil)
	rec := httptest.NewRecorder()

	consultaCEP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado %d. Body: %s", rec.Code, http.StatusOK, rec.Body.String())
	}

	var resposta Temperatura
	err := json.Unmarshal(rec.Body.Bytes(), &resposta)
	if err != nil {
		t.Fatalf("resposta não é um JSON válido: %v", err)
	}

	// Sanity checks: Celsius válido e conversões consistentes
	if resposta.TempC < -90 || resposta.TempC > 60 {
		t.Errorf("temp_C fora da faixa plausível: %v", resposta.TempC)
	}
	esperadoF := resposta.TempC*1.8 + 32
	if math.Abs(resposta.TempF-esperadoF) > 0.01 {
		t.Errorf("temp_F = %v, esperado %v", resposta.TempF, esperadoF)
	}
	esperadoK := resposta.TempC + 273
	if math.Abs(resposta.TempK-esperadoK) > 0.01 {
		t.Errorf("temp_K = %v, esperado %v", resposta.TempK, esperadoK)
	}
}

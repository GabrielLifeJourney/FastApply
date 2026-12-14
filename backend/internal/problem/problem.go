// Package problem writes API errors as RFC 9457 problem details.
package problem

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	NoSession       Code = "sem_sessao"
	NotFound        Code = "nao_encontrado"
	OriginRefused   Code = "origem_recusada"
	TooManyAttempts Code = "muitas_tentativas"
	Internal        Code = "erro_interno"
)

type body struct {
	Type   string `json:"type"`
	Title  string `json:"title"`
	Status int    `json:"status"`
	Detail string `json:"detail"`
	Code   Code   `json:"codigo"`
}

func Write(w http.ResponseWriter, status int, code Code, detail string) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body{"about:blank", http.StatusText(status), status, detail, code})
}

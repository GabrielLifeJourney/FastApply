package application

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/lucasmarujo/FastApply/backend/internal/problem"
)

const (
	// maxBody fits the longest notes with every character escaped.
	maxBody    = 128 << 10
	maxName    = 200
	maxNotes   = 10_000
	keyHeader  = "Idempotency-Key"
	firstStage = "enviada"
)

var (
	platforms = []string{"LinkedIn", "Gupy", "Ashby", "Greenhouse", "Lever"}
	stages    = []string{firstStage, "triagem", "tecnica", "final", "oferta", "recusada"}

	keyPattern = regexp.MustCompile(`^[!-~]{1,200}$`)
)

// fields keeps each value raw, so that one wrong type does not hide the other wrong fields.
type fields map[string]json.RawMessage

// read reports whether the field came with a value of the right type.
func read[T any](body fields, name string) (value T, ok bool) {
	raw, sent := body[name]
	if !sent || bytes.Equal(raw, []byte("null")) {
		return value, false
	}
	return value, json.Unmarshal(raw, &value) == nil
}

// readBody answers the request itself when the body cannot be read.
func readBody(w http.ResponseWriter, r *http.Request) (body fields, ok bool) {
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBody))
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		problem.Write(w, http.StatusRequestEntityTooLarge, problem.TooLarge, "O pedido passa de 128 KiB.")
		return nil, false
	}
	if err != nil || json.Unmarshal(raw, &body) != nil {
		refuseRequest(w)
		return nil, false
	}
	return body, true
}

func refuseRequest(w http.ResponseWriter, wrong ...problem.Field) {
	problem.Write(w, http.StatusBadRequest, problem.InvalidRequest, "Não deu para entender o pedido.", wrong...)
}

func refuseFields(w http.ResponseWriter, wrong []problem.Field) {
	problem.Write(w, http.StatusUnprocessableEntity, problem.InvalidFields, "Confira os campos e tente de novo.", wrong...)
}

type newApplication struct{ company, role, platform string }

func readNew(body fields) (input newApplication, wrong []problem.Field) {
	name := func(field string) string {
		value, _ := read[string](body, field)
		value = strings.TrimSpace(value)
		if value == "" || utf8.RuneCountInString(value) > maxName || strings.ContainsFunc(value, unicode.IsControl) {
			wrong = append(wrong, problem.Field{Name: field, Message: fmt.Sprintf("Escreva um texto de 1 a %d caracteres, em uma linha.", maxName)})
		}
		return value
	}
	input.company, input.role = name("empresa"), name("cargo")
	input.platform, _ = read[string](body, "plataforma")
	if !slices.Contains(platforms, input.platform) {
		wrong = append(wrong, oneOf("plataforma", platforms))
	}
	if _, sent := body["etapa"]; sent {
		if first, _ := read[string](body, "etapa"); first != firstStage {
			wrong = append(wrong, oneOf("etapa", []string{firstStage}))
		}
	}
	return input, wrong
}

func oneOf(field string, values []string) problem.Field {
	return problem.Field{Name: field, Message: "Use um destes valores: " + strings.Join(values, ", ") + "."}
}

// searchable drops accents and case the way the portal does in frontend/src/dominio/funil.ts.
func searchable(text string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if r >= '̀' && r <= 'ͯ' {
			return -1
		}
		return r
	}, norm.NFD.String(text)))
}

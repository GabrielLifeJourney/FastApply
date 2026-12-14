package application

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lucasmarujo/FastApply/backend/internal/problem"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	maxPage      = 1_000_000
	maxSearch    = 200
)

// filter leaves empty what the person did not choose.
type filter struct {
	search          string
	stage           string
	platform        string
	includeArchived bool
	page            int
	limit           int
}

func readFilter(query url.Values) (f filter, wrong []problem.Field) {
	choice := func(name string, values []string) string {
		value := query.Get(name)
		if query.Has(name) && !slices.Contains(values, value) {
			wrong = append(wrong, oneOf(name, values))
		}
		return value
	}
	number := func(name string, standard, highest int) int {
		if !query.Has(name) {
			return standard
		}
		value, err := strconv.Atoi(query.Get(name))
		if err != nil || value < 1 || value > highest {
			wrong = append(wrong, problem.Field{Name: name, Message: fmt.Sprintf("Use um número inteiro de 1 a %d.", highest)})
		}
		return value
	}

	search := strings.TrimSpace(query.Get("busca"))
	if !utf8.ValidString(search) || utf8.RuneCountInString(search) > maxSearch || strings.ContainsFunc(search, unicode.IsControl) {
		wrong = append(wrong, problem.Field{Name: "busca", Message: fmt.Sprintf("Escreva um texto de até %d caracteres, em uma linha.", maxSearch)})
	}
	f.search = searchable(search)
	f.stage = choice("etapa", stages)
	f.platform = choice("plataforma", platforms)
	f.includeArchived = choice("incluirArquivadas", []string{"true", "false"}) == "true"
	f.page = number("pagina", 1, maxPage)
	f.limit = number("limite", defaultLimit, maxLimit)
	return f, wrong
}

package servidor

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func servidorDeTeste(saida io.Writer, handler http.HandlerFunc) *http.Server {
	registro := slog.New(slog.NewJSONHandler(saida, nil))
	return Novo(registro, Route{Pattern: "GET /teste", Handler: handler})
}

func TestIdentificadorDoPedido(t *testing.T) {
	const valido = "123e4567-e89b-42d3-a456-426614174000"
	casos := []struct {
		nome, enviado string
		mantem        bool
	}{
		{"válido é mantido", valido, true},
		{"inválido é substituído", "qualquer-coisa", false},
		{"ausente é gerado", "", false},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			var noContexto string
			srv := servidorDeTeste(io.Discard, func(_ http.ResponseWriter, pedido *http.Request) {
				noContexto = requestIDDoContexto(pedido.Context())
			})
			pedido := httptest.NewRequest(http.MethodGet, "/teste", nil)
			pedido.Header.Set("X-Request-ID", caso.enviado)
			resposta := httptest.NewRecorder()
			srv.Handler.ServeHTTP(resposta, pedido)

			id := resposta.Header().Get("X-Request-ID")
			if !requestIDValido(id) || id != noContexto {
				t.Fatalf("identificador = %q, no contexto = %q", id, noContexto)
			}
			if (id == caso.enviado) != caso.mantem {
				t.Errorf("enviado %q, recebido %q", caso.enviado, id)
			}
		})
	}
}

func TestPanicAntesDaResposta(t *testing.T) {
	var saida bytes.Buffer
	srv := servidorDeTeste(&saida, func(http.ResponseWriter, *http.Request) {
		panic("falha de teste")
	})
	resposta := httptest.NewRecorder()
	srv.Handler.ServeHTTP(resposta, httptest.NewRequest(http.MethodGet, "/teste", nil))

	if resposta.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500", resposta.Code)
	}
	for _, trecho := range []string{`"erro":"falha de teste"`, `"stack":`, `"status":500`} {
		if !strings.Contains(saida.String(), trecho) {
			t.Errorf("o log não tem %s: %s", trecho, saida.String())
		}
	}
}

func TestPanicQueDerrubaAConexao(t *testing.T) {
	casos := []struct {
		nome    string
		handler http.HandlerFunc
		valor   any
	}{
		{"depois de escrever", func(w http.ResponseWriter, _ *http.Request) {
			_, _ = io.WriteString(w, "metade")
			panic("falha de teste")
		}, "falha de teste"},
		{"depois do envio antecipado", func(w http.ResponseWriter, _ *http.Request) {
			_ = http.NewResponseController(w).Flush()
			panic("falha de teste")
		}, "falha de teste"},
		{"interrupção do handler", func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		}, http.ErrAbortHandler},
	}
	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			srv := servidorDeTeste(io.Discard, caso.handler)
			defer func() {
				if recuperado := recover(); recuperado != caso.valor {
					t.Errorf("panic = %v, esperado %v", recuperado, caso.valor)
				}
			}()
			srv.Handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/teste", nil))
		})
	}
}

func TestLimiteDeCabecalho(t *testing.T) {
	teste := httptest.NewUnstartedServer(nil)
	teste.Config = Novo(slog.New(slog.DiscardHandler))
	teste.Start()
	defer teste.Close()

	pedido, err := http.NewRequestWithContext(t.Context(), http.MethodGet, teste.URL+"/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}
	pedido.Header.Set("X-Grande", strings.Repeat("a", 32<<10))
	resposta, err := teste.Client().Do(pedido)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resposta.Body.Close() }()

	if resposta.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
		t.Fatalf("status = %d, esperado 431", resposta.StatusCode)
	}
}

package servidor

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/lucasmarujo/FastApply/backend/internal/problem"
)

func gerarRequestID() (string, error) {
	bytes := make([]byte, 16)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80

	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		bytes[0:4],
		bytes[4:6],
		bytes[6:8],
		bytes[8:10],
		bytes[10:16],
	), nil
}

var uuidPattern = regexp.MustCompile(
	`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`,
)

func requestIDValido(id string) bool {
	return uuidPattern.MatchString(id)
}

type requestIDKey struct{}

func requestIDDoContexto(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}

type respostaObservada struct {
	http.ResponseWriter
	status int
}

func (r *respostaObservada) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

func (r *respostaObservada) Write(corpo []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.ResponseWriter.Write(corpo)
}

// FlushError marca a resposta como iniciada: o envio antecipado grava o
// cabeçalho sem passar por WriteHeader nem Write.
func (r *respostaObservada) FlushError() error {
	err := http.NewResponseController(r.ResponseWriter).Flush()
	if err == nil && r.status == 0 {
		r.status = http.StatusOK
	}
	return err
}

func (r *respostaObservada) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func registrarPedidos(registro *slog.Logger, proximo http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, pedido *http.Request) {
		inicio := time.Now()
		resposta := &respostaObservada{ResponseWriter: w}
		requestID := pedido.Header.Get("X-Request-ID")

		if !requestIDValido(requestID) {
			var err error
			requestID, err = gerarRequestID()
			if err != nil {
				registro.Error("falha ao gerar identificador da requisição", "erro", err)
				problem.Write(
					w,
					http.StatusInternalServerError,
					problem.Internal,
					"Ocorreu um erro interno.",
				)
				return
			}
		}

		pedido = pedido.WithContext(
			context.WithValue(pedido.Context(), requestIDKey{}, requestID),
		)
		resposta.Header().Set("X-Request-ID", requestID)
		func() {
			defer func() {
				recuperado := recover()
				if recuperado == nil {
					return
				}
				// Interrupção pedida pelo próprio handler: o net/http trata.
				if recuperado == http.ErrAbortHandler {
					panic(recuperado)
				}
				registro.ErrorContext(
					pedido.Context(),
					"panic durante o processamento do pedido",
					"request_id", requestIDDoContexto(pedido.Context()),
					"erro", recuperado,
					"stack", string(debug.Stack()),
				)
				// Com a resposta já iniciada, só derrubar a conexão mostra a
				// falha ao cliente.
				if resposta.status != 0 {
					panic(recuperado)
				}
				problem.Write(
					resposta,
					http.StatusInternalServerError,
					problem.Internal,
					"Ocorreu um erro interno.",
				)
			}()

			proximo.ServeHTTP(resposta, pedido)
		}()
		if resposta.status == 0 {
			resposta.status = http.StatusOK
		}
		registro.InfoContext(pedido.Context(), "pedido",
			"request_id", requestIDDoContexto(pedido.Context()),
			"metodo", pedido.Method,
			"rota", pedido.Pattern,
			"status", resposta.status,
			"duracao_ms", time.Since(inicio).Milliseconds(),
		)
	})
}

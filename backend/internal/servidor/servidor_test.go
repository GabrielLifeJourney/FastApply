
package servidor

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const espera = 5 * time.Second

func TestRotas(t *testing.T) {
	casos := []struct {
		nome, metodo, caminho string
		status                int
	}{
		{"saúde", http.MethodGet, "/healthz", http.StatusOK},
		{"método errado", http.MethodPost, "/healthz", http.StatusMethodNotAllowed},
		{"rota que não existe", http.MethodGet, "/nada", http.StatusNotFound},
	}

	for _, caso := range casos {
		t.Run(caso.nome, func(t *testing.T) {
			resposta := httptest.NewRecorder()
			Novo(slog.New(slog.DiscardHandler)).Handler.ServeHTTP(
				resposta,
				httptest.NewRequest(caso.metodo, caso.caminho, nil),
			)

			if resposta.Code != caso.status {
				t.Fatalf("status = %d, esperado %d", resposta.Code, caso.status)
			}
		})
	}
}

func TestRegistroDoPedidoNaoGuardaOEndereco(t *testing.T) {
	var saida bytes.Buffer
	srv := Novo(slog.New(slog.NewJSONHandler(&saida, nil)))
	resposta := httptest.NewRecorder()

	srv.Handler.ServeHTTP(
		resposta,
		httptest.NewRequest(http.MethodGet, "/healthz?token=valor-secreto", nil),
	)

	var linha struct {
		Metodo    string `json:"metodo"`
		Rota      string `json:"rota"`
		Status    int    `json:"status"`
		RequestID string `json:"request_id"`
	}

	if err := json.Unmarshal(saida.Bytes(), &linha); err != nil {
		t.Fatalf("o log não é JSON: %v", err)
	}

	if linha.Metodo != http.MethodGet ||
		linha.Rota != "GET /healthz" ||
		linha.Status != http.StatusOK {
		t.Errorf("log inesperado: %+v", linha)
	}

	idResposta := resposta.Header().Get("X-Request-ID")

	if linha.RequestID == "" || linha.RequestID != idResposta {
		t.Fatalf(
			"ID do log (%q) diferente do ID da resposta (%q)",
			linha.RequestID,
			idResposta,
		)
	}

	if strings.Contains(saida.String(), "valor-secreto") {
		t.Errorf("o log mostra o endereço completo: %s", saida.String())
	}
}

func TestPreservaRequestIDValido(t *testing.T) {
	id := "550e8400-e29b-41d4-a716-446655440000"

	pedido := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	pedido.Header.Set("X-Request-ID", id)

	resposta := httptest.NewRecorder()
	Novo(slog.New(slog.DiscardHandler)).Handler.ServeHTTP(resposta, pedido)

	if recebido := resposta.Header().Get("X-Request-ID"); recebido != id {
		t.Fatalf("Request ID = %q, esperado %q", recebido, id)
	}
}

func TestGeraRequestIDQuandoAusente(t *testing.T) {
	pedido := httptest.NewRequest(http.MethodGet, "/healthz", nil)

	resposta := httptest.NewRecorder()
	Novo(slog.New(slog.DiscardHandler)).Handler.ServeHTTP(resposta, pedido)

	id := resposta.Header().Get("X-Request-ID")

	if !requestIDValido(id) {
		t.Fatalf("Request ID gerado inválido: %q", id)
	}
}

func TestSubstituiRequestIDInvalido(t *testing.T) {
	pedido := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	pedido.Header.Set("X-Request-ID", "id-invalido")

	resposta := httptest.NewRecorder()
	Novo(slog.New(slog.DiscardHandler)).Handler.ServeHTTP(resposta, pedido)

	id := resposta.Header().Get("X-Request-ID")

	if !requestIDValido(id) {
		t.Fatalf("Request ID gerado inválido: %q", id)
	}

	if id == "id-invalido" {
		t.Fatal("o servidor preservou um Request ID inválido")
	}
}

func TestTemposLimite(t *testing.T) {
	srv := Novo(slog.New(slog.DiscardHandler))

	if srv.ReadHeaderTimeout <= 0 ||
		srv.ReadTimeout <= 0 ||
		srv.WriteTimeout <= 0 ||
		srv.IdleTimeout <= 0 {
		t.Fatal("o servidor precisa de tempo limite de leitura, escrita e ociosidade")
	}

	if tempoEncerramento <= srv.WriteTimeout {
		t.Fatal("o encerramento precisa esperar mais do que a resposta mais longa")
	}
}

func TestEncerraDepoisDoPedidoEmAndamento(t *testing.T) {
	registro := slog.New(slog.DiscardHandler)
	srv := Novo(registro)

	chegou, liberar := make(chan struct{}), make(chan struct{})

	srv.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(chegou)
		<-liberar
		_, _ = io.WriteString(w, "completo")
	})

	ouvinte, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	ctx, parar := context.WithCancel(t.Context())
	defer parar()

	fim := make(chan error, 1)
	go func() {
		fim <- Executar(ctx, srv, ouvinte, registro)
	}()

	type resultado struct {
		corpo string
		err   error
	}

	pedido := make(chan resultado, 1)

	go func() {
		resposta, err := http.Get("http://" + ouvinte.Addr().String())
		if err != nil {
			pedido <- resultado{err: err}
			return
		}

		defer func() {
			if err := resposta.Body.Close(); err != nil {
				t.Errorf("erro ao fechar corpo da resposta: %v", err)
			}
		}()

		corpo, err := io.ReadAll(resposta.Body)
		pedido <- resultado{string(corpo), err}
	}()

	<-chegou
	parar()

	select {
	case err := <-fim:
		t.Fatalf("encerrou antes de terminar o pedido: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(liberar)

	if r := <-pedido; r.err != nil || r.corpo != "completo" {
		t.Fatalf("o pedido não terminou: %+v", r)
	}

	select {
	case err := <-fim:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(espera):
		t.Fatal("a API não encerrou")
	}
}

func TestRecuperaPanicEContinuaAtendendoPedidos(t *testing.T) {
	var saida bytes.Buffer
	registro := slog.New(slog.NewJSONHandler(&saida, nil))

	chamadas := 0

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chamadas++

		if chamadas == 1 {
			panic("token-secreto")
		}

		w.WriteHeader(http.StatusOK)
	})

	servidor := registrarPedidos(registro, handler)

	requestID := "550e8400-e29b-41d4-a716-446655440000"

	primeira := httptest.NewRecorder()
	pedido1 := httptest.NewRequest(http.MethodGet, "/", nil)
	pedido1.Header.Set("X-Request-ID", requestID)

	servidor.ServeHTTP(primeira, pedido1)

	if primeira.Code != http.StatusInternalServerError {
		t.Fatalf("primeira resposta = %d, esperado 500", primeira.Code)
	}

	if primeira.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("Content-Type inesperado: %s", primeira.Header().Get("Content-Type"))
	}

	if strings.Contains(primeira.Body.String(), "token-secreto") {
		t.Error("a resposta expôs o conteúdo do panic")
	}

	segunda := httptest.NewRecorder()
	pedido2 := httptest.NewRequest(http.MethodGet, "/", nil)

	servidor.ServeHTTP(segunda, pedido2)

	if segunda.Code != http.StatusOK {
		t.Fatalf("segunda resposta = %d, esperado 200", segunda.Code)
	}

	if !strings.Contains(saida.String(), requestID) {
		t.Error("o log não contém o Request ID")
	}

	if strings.Contains(saida.String(), "token-secreto") {
		t.Error("o log expôs o conteúdo do panic")
	}
}

func TestLimiteCabecalho(t *testing.T) {
	registro := slog.New(slog.DiscardHandler)
	srv := Novo(registro)

	ouvinte, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	erroServidor := make(chan error, 1)
	go func() {
		erroServidor <- srv.Serve(ouvinte)
	}()

	t.Cleanup(func() {
		if err := srv.Close(); err != nil {
			t.Errorf("erro ao fechar servidor: %v", err)
		}

		if err := <-erroServidor; err != nil && err != http.ErrServerClosed {
			t.Errorf("erro ao encerrar servidor: %v", err)
		}
	})

	conexao, err := net.Dial("tcp", ouvinte.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := conexao.Close(); err != nil {
			t.Errorf("erro ao fechar conexão: %v", err)
		}
	})

	if err := conexao.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	pedido := "GET /healthz HTTP/1.1\r\n" +
		"Host: localhost\r\n" +
		"X-Teste: " + strings.Repeat("a", limiteCabecalho*2) +
		"\r\n\r\n"

	if _, err := io.WriteString(conexao, pedido); err != nil {
		t.Fatal(err)
	}

	resposta, err := http.ReadResponse(
		bufio.NewReader(conexao),
		&http.Request{Method: http.MethodGet},
	)
	if err != nil {
		t.Fatalf("erro ao ler resposta do servidor: %v", err)
	}

	t.Cleanup(func() {
		if err := resposta.Body.Close(); err != nil {
			t.Errorf("erro ao fechar corpo da resposta: %v", err)
		}
	})

	if resposta.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
		t.Fatalf(
			"status = %d, esperado %d",
			resposta.StatusCode,
			http.StatusRequestHeaderFieldsTooLarge,
		)
	}
}

package anki

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/ranslmwarezz/anki-erro/internal/ai"
)

const ( defaultAnkiURL = "http://127.0.0.1:8765"
		defaultDeckName = "Caderno de Erros - Concursos"
		defaultModelNanem = "Cartao de Erros"
)

type Client struct {
	httpClient *http.Client
	endpoint   string
}

type ankiRequest struct {
	Action  string `json:"action"`
	Version int    `json:"version"`
	Params  any    `json:"params,omitempty"`
}

type ankiResponse struct {
	Result any `json:"result"`
	Error any `json:"error"`
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		endpoint:   defaultAnkiURL,
	}
}

func (a *Client) doRequest(ctx context.Context, action string, params any) error {

	payload := ankiRequest{
		Action:  action,
		Version: 6,
		Params:  params,
	}

	bodyBytes, err := json.Marshal(payload)

	if err != nil {
		return fmt.Errorf("erro ao serializar payload (%s): %w", action, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint, bytes.NewReader(bodyBytes))

	if err != nil {
		return fmt.Errorf("erro ao criar requisição HTTP (%s): %w", action, err)
	}

	req.Header.Set("Content-type", "application/json")

	resp, err := a.httpClient.Do(req)

	if err != nil {
		return fmt.Errorf("falha na comunicação com o AnkiConnect (verifique se Anki Desktop está aberto): %w", err)
	}

	defer resp.Body.Close()

	// de json para struct em go
	var ankiResp ankiResponse
	if err := json.NewDecoder(resp.Body).Decode(&ankiResp); err != nil {
		return fmt.Errorf("erro ao decodificar a resposta do AnkiConnect (%s): %w", action, err)
	}

	if ankiResp.Error != nil {
		return fmt.Errorf("erro no AnkiConnect (%s): %v", action, ankiResp.Error)
	}
	return nil
}

func (a *Client) SaveCard(ctx context.Context, card *ai.CardData, imgPNG []byte) error {

	fundamentoVerso := card.FundamentoVerso

	if card.IncluirPrintVerso && len(imgPNG) > 0 {
		filename := fmt.Sprintf("anki_erro_%d.png", time.Now().UnixNano())
		base64Data := base64.StdEncoding.EncodeToString(imgPNG)

		mediaParams := map[string]any{
			"filename": filename,
			"data":     base64Data,
		}
		if err := a.doRequest(ctx, "storeMediaFile", mediaParams); err != nil {
			return fmt.Errorf("falha ao salvar imagem no Anki: %w", err)
		}

		fundamentoVerso += fmt.Sprintf(`<br><br><img src="%s">`, filename)

	}

	noteParams := map[string]any{
		"note": map[string]any{
			"deckName":  defaultDeckName,
			"modelName": defaultModelNanem,
			"fields": map[string]string{
				"Materia":          card.Materia,
				"Assunto":          card.Assunto,
				"Banca_Prova":      card.BancaProva,
				"Causa_Erro":       card.CausaErro,
				"Gatilho_Frente":   card.GatilhoFrente,
				"Fundamento_Verso": fundamentoVerso,
			},
			"options": map[string]bool{
				"allowDuplicate": false,
			},
			"tags": card.Tags,
		},
	}

	if err := a.doRequest(ctx, "addNote", noteParams); err != nil {
		return fmt.Errorf("falha ao adicionar a nota no Anki %w", err)
	}

	if err := a.doRequest(ctx, "sync", nil); err != nil {
		return fmt.Errorf("nota salva localmente, mas aconteceu uma falha ao sincronizar: %w", err)
	}
	return nil
}

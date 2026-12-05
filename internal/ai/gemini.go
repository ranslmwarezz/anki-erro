package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

const systemInstruction = `Você é um especialista em concursos públicos criando cartões de revisão ativa (Anki) a partir de questões erradas.

Regras obrigatórias de conteúdo:
1. gatilho_frente: Crie uma pergunta curta e direta (máximo 2 linhas) que cobre o conceito central necessário para acertar a questão. NUNCA copie o enunciado longo da prova e NUNCA liste alternativas (A, B, C, D, E). Se for pegadinha de redação, transforme em uma afirmação curta para julgar como Certa ou Errada.
2. fundamento_verso: Estruture em dois blocos curtos (máximo 4 linhas no total):
   - Primeiro, a regra seca, artigo de lei, comando ou conceito que resolve a questão.
   - Depois de pular linha, explique em 1 frase objetiva por que a alternativa marcada pelo candidato está incorreta ou qual foi a confusão.
3. causa_erro: Classifique estritamente como "Teoria" (desconhecimento do conceito), "Pegadinha" (troca de termos, exceção, inversão da banca) ou "Atenção" (erro de leitura como "exceto" ou "incorreta").
4. incluir_print_verso: Retorne true APENAS se a imagem contiver trecho de código, query SQL, comando de terminal, diagrama (UML, redes), tabela ou fórmula matemática. Para questões puramente de texto, retorne false.
5. tags: Gere de 2 a 4 tags em minúsculo, sem acentos e sem espaços (use hífen), sempre incluindo "erro::<causa>" e a matéria/banca (ex.: ["erro::teoria", "ti", "banco-de-dados", "cesgranrio"]).

Formatação:
- O Anki renderiza HTML, NÃO Markdown. Nunca use **asteriscos** ou quebras \n.
- Use <b> para destacar palavras-chave, <i> para termos técnicos/estrangeiros e <br><br> para separar parágrafos no verso.`

type Client struct {
	genaiClient *genai.Client
}

type CardData struct {
	Materia string `json:"materia"`
	Assunto string `json:"assunto"`
	BancaProva string `json:"banca_prova"`
	CausaErro string `json:"causa_erro"`
	GatilhoFrente string `json:"gatilho_frente"`
	FundamentoVerso string `json:"fundamento_verso"`
	Tags []string `json:"tags"`
	IncluirPrintVerso bool `json:"incluir_print_verso"`
}

func NewClient(ctx context.Context) (*Client, error) {

	gc, err := genai.NewClient(ctx, nil)
	
	if err != nil {
		return nil, fmt.Errorf("erro ao inicializar o cliente gemini: %w", err)
	}

	return &Client{genaiClient: gc}, nil

}

func (c *Client) GenerateCard(ctx context.Context, imgPNG []byte, marcada, gabarito, provaHint string) (*CardData, error) {

	prompt := buildPrompt(marcada, gabarito, provaHint)

	contents := []*genai.Content{{
		Role: genai.RoleUser,
		Parts: []*genai.Part{
			genai.NewPartFromText(prompt),
			genai.NewPartFromBytes(imgPNG, "image/png"),
		},
	}}

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				genai.NewPartFromText(systemInstruction),
			},
		},
		ResponseMIMEType: "application/json",
		ResponseSchema: cardResponseSchema(),
	}

	resp, err := c.genaiClient.Models.GenerateContent(ctx, "gemini-3.5-flash-lite", contents, config)

	if err != nil {
		return nil, fmt.Errorf("falha na chamada ao Gemini: %w", err)
	}
	
	rawJSON := resp.Text()

	if strings.TrimSpace(rawJSON) == "" {
		return nil, fmt.Errorf("a API retornou uma resposta vazia")
	}

	var card CardData
	
	if err := json.Unmarshal([]byte(rawJSON), &card);
	err != nil {
		return nil, fmt.Errorf("falha ao desserializar o cartão (%s): %w", rawJSON, err)
	}
	return &card, nil
}

func buildPrompt(marcada, gabarito, provaHint string) string {

	if strings.TrimSpace(provaHint) == "" {
		provaHint = "Não informada (tente identificar pelo cabeçalho da imagem, se houver)"
	}

	return fmt.Sprintf(`Analise a questão de concurso na imagem anexada e gere os dados do cartão de erro.

- Alternativa marcada pelo candidato: %s
- Gabarito oficial: %s
- Prova / Banca informada: %s`, marcada, gabarito, provaHint)

}

func cardResponseSchema() *genai.Schema {
	return &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"materia": {Type: genai.TypeString},
			"assunto": {Type: genai.TypeString},
			"banca_prova": {Type: genai.TypeString},
			"causa_erro": {Type: genai.TypeString, Enum: []string{"Teoria", "Pegadinha", "Atenção"}},
			"gatilho_frente": {Type: genai.TypeString},
			"fundamento_verso": {Type: genai.TypeString},
			"tags": {
				Type: genai.TypeArray,
				Items: &genai.Schema{Type: genai.TypeString},
			},
			"incluir_print_verso": {Type: genai.TypeBoolean},
		},
		Required: []string{
			"materia",
			"assunto",
			"banca_prova",
			"causa_erro",
			"gatilho_frente",
			"fundamento_verso",
			"tags",
			"incluir_print_verso",
		},
	}
}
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
1. analise_previa: Antes de criar o cartão, explique objetivamente em 2 frases: (a) qual regra exata torna o gabarito oficial correto e (b) qual erro específico invalida a alternativa marcada pelo candidato. Ignore completamente as outras alternativas da questão.
2. gatilho_frente: Crie uma pergunta curta e direta (máximo 2 linhas) cobrando APENAS a regra central do gabarito oficial. NUNCA copie o enunciado longo e NUNCA liste alternativas (A, B, C, D, E).
3. fundamento_verso: Estruture em três microblocos de no máximo 1 frase curta cada:
   - Bloco 1: A regra seca que justifica o gabarito oficial (use <b> nas palavras-chave).
   - Bloco 2: Um exemplo prático curto e correto aplicando essa mesma regra, precedido de <i>Ex.:</i>.
   - Bloco 3: O erro exato da construção escolhida pelo candidato, NUNCA citando letras de alternativas (proibido escrever "alternativa D", "letra B", etc.).
4. causa_erro: Classifique estritamente como "Teoria", "Pegadinha" ou "Atenção".
5. incluir_print_verso: Retorne true APENAS se a imagem contiver código, SQL, comando de terminal, diagrama, tabela ou fórmula matemática. Para questões apenas de texto, retorne false.
6. tags: Gere de 2 a 4 tags em minúsculo, sem acentos e sem espaços (use hífen), sempre incluindo "erro::<causa>" e a matéria/banca.

Formatação:
- O Anki renderiza HTML, NÃO Markdown. Nunca use **asteriscos** ou quebras \n.
- Use <b> para destacar palavras-chave, <i> para termos técnicos/exemplos e <br><br> para separar os três blocos no verso.
- Escreva em português padrão com acentuação e cedilha corretas em todos os campos de texto (a regra "sem acentos" vale EXCLUSIVAMENTE para o campo tags).`

type Client struct {
	genaiClient *genai.Client
}

type CardData struct {
	AnalisePrevia     string   `json:"analise_previa"`
	Materia           string   `json:"materia"`
	Assunto           string   `json:"assunto"`
	BancaProva        string   `json:"banca_prova"`
	CausaErro         string   `json:"causa_erro"`
	GatilhoFrente     string   `json:"gatilho_frente"`
	FundamentoVerso   string   `json:"fundamento_verso"`
	Tags              []string `json:"tags"`
	IncluirPrintVerso bool     `json:"incluir_print_verso"`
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
		Temperature:      genai.Ptr[float32](0.1),
		ResponseMIMEType: "application/json",
		ResponseSchema:   cardResponseSchema(),
		ThinkingConfig: &genai.ThinkingConfig{
			ThinkingBudget: genai.Ptr[int32](1024),
		},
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

	if err := json.Unmarshal([]byte(rawJSON), &card); err != nil {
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
			"analise_previa":   {Type: genai.TypeString},
			"materia":          {Type: genai.TypeString},
			"assunto":          {Type: genai.TypeString},
			"banca_prova":      {Type: genai.TypeString},
			"causa_erro":       {Type: genai.TypeString, Enum: []string{"Teoria", "Pegadinha", "Atenção"}},
			"gatilho_frente":   {Type: genai.TypeString},
			"fundamento_verso": {Type: genai.TypeString},
			"tags": {
				Type:  genai.TypeArray,
				Items: &genai.Schema{Type: genai.TypeString},
			},
			"incluir_print_verso": {Type: genai.TypeBoolean},
		},
		Required: []string{
			"analise_previa",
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

package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ranslmwarezz/anki-erro/internal/ai"
	"github.com/ranslmwarezz/anki-erro/internal/anki"
	"github.com/ranslmwarezz/anki-erro/internal/clipboard"
)

func main() {

	provaFlag := flag.String("prova", "", "Nome da prova/banca (opcional; fallback para ANKI_PROVA)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Uso: anki-erro [-prova \"Concurso - Banca\"] <marcada> <gabarito>\n\n")
		fmt.Fprintf(os.Stderr, "Exemplo:\n  anki-erro -prova \"Caixa TI 2024 - Cesgranrio\" B D\n\nFlags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	args := flag.Args()
	
	if len(args) < 2 {
		flag.Usage()
		os.Exit(1)
	}
	
	marcada := strings.ToUpper((strings.TrimSpace(args[0])))
	gabarito := strings.ToUpper(strings.TrimSpace(args[1]))

	provaHint := strings.TrimSpace(*provaFlag)

	if provaHint == "" {
		provaHint = strings.TrimSpace(os.Getenv("ANKI_PROVA"))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	fmt.Println("Lendo imagem do clipboard...")
	img, err := clipboard.ReadImagePNG()

	if err != nil {
		fatalf("Erro ao ler imagem do clipboard: %w", err)
	}

	fmt.Println("Gemini está analisando a questão...")
	aiClient, err := ai.NewClient(ctx)

	card, err := aiClient.GenerateCard(ctx, img, marcada, gabarito, provaHint)
	
	if err != nil {
		fatalf("Erro ao gerar flashcard: %v", err)
	}

	fmt.Println("Salvando no Anki...")
	ankiClient := anki.NewClient()

	if err := ankiClient.SaveCard(ctx, card, img); err != nil {
		fatalf("Erro ao salvar no Anki: %v", err)
	}

	fmt.Printf("\n✔ Cartão salvo e sincronizado!\n")
	fmt.Printf("  Matéria : %s (%s)\n", card.Materia, card.Assunto)
	fmt.Printf("  Causa   : %s | Print no verso: %v\n", card.CausaErro, card.IncluirPrintVerso)
	fmt.Printf("  Gatilho : %s\n", card.GatilhoFrente)

}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "\n✖ "+format+"\n", args...)
	os.Exit(1)
}

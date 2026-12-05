package clipboard

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
)

type clipBoardCmd struct {
	name string
	args []string
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

func ReadImagePNG() ([]byte, error) {
	// Fallback (plano B): a função tenta ler a imagem do clipboard usando o xclip e,
	// se não conseguir, tenta usar o wl-paste.
	commands := []clipBoardCmd{
		{name: "xclip", args: []string{"-selection", "clipboard", "-t", "image/png", "-o"}},
		{name: "wl-paste", args: []string{"--no-newline", "--type", "image/png"}},
	}

	var errs []error 
	for _, cmd := range commands {
		output, err := tryRead(cmd)
		if err == nil && len(output) > 0 {
			return output, nil
		}
		errs = append(errs, fmt.Errorf("falha ao tentar ler com %q: %w", cmd.name, err))
	}

	return nil, fmt.Errorf("%w", errors.Join(errs...))

}

func tryRead(c clipBoardCmd) ([]byte, error) {

	// executa os comandos dos sistema
		cmd := exec.Command(c.name, c.args...)

	// verifica se houve erro na execução do comando
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	if !bytes.HasPrefix(output, pngSignature) {
		return nil, errors.New("o arquivo não é um PNG válido")
	}

	return output, nil

}

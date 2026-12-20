package tui

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Prompter encapsula leitura e escrita interativa (funciona em Linux, macOS e Windows).
type Prompter struct {
	In  *bufio.Reader
	Out io.Writer
}

// NewPrompter cria um Prompter para os streams informados.
func NewPrompter(in io.Reader, out io.Writer) *Prompter {
	return &Prompter{In: bufio.NewReader(in), Out: out}
}

func (p *Prompter) line(prompt string) (string, error) {
	fmt.Fprint(p.Out, prompt)
	s, err := p.In.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimSpace(s), nil
}

// Confirm exibe uma pergunta Sim/Não com valor padrão.
func (p *Prompter) Confirm(question string, defaultYes bool) (bool, error) {
	hint := "[s/N]"
	if defaultYes {
		hint = "[S/n]"
	}
	for {
		ans, err := p.line(fmt.Sprintf("%s %s: ", question, hint))
		if err != nil {
			return defaultYes, err
		}
		ans = strings.ToLower(ans)
		if ans == "" {
			return defaultYes, nil
		}
		if ans == "s" || ans == "sim" || ans == "y" || ans == "yes" {
			return true, nil
		}
		if ans == "n" || ans == "nao" || ans == "não" || ans == "no" {
			return false, nil
		}
		fmt.Fprintln(p.Out, "  Digite 's' para sim ou 'n' para não.")
	}
}

// Float lê um número decimal (aceita vírgula ou ponto).
func (p *Prompter) Float(question string, def float64) (float64, error) {
	for {
		ans, err := p.line(fmt.Sprintf("%s [padrão %.4f]: ", question, def))
		if err != nil {
			return def, err
		}
		if ans == "" {
			return def, nil
		}
		ans = strings.ReplaceAll(ans, ",", ".")
		v, parseErr := strconv.ParseFloat(ans, 64)
		if parseErr != nil {
			fmt.Fprintln(p.Out, "  Valor inválido, tente novamente.")
			continue
		}
		return v, nil
	}
}

// Text lê uma string com valor padrão.
func (p *Prompter) Text(question, def string) (string, error) {
	prompt := fmt.Sprintf("%s: ", question)
	if def != "" {
		prompt = fmt.Sprintf("%s [%s]: ", question, def)
	}
	ans, err := p.line(prompt)
	if err != nil {
		return def, err
	}
	if ans == "" {
		return def, nil
	}
	return ans, nil
}

// ChooseOne exibe uma lista numerada e retorna o índice escolhido (0-based).
func (p *Prompter) ChooseOne(title string, options []string, defaultIdx int) (int, error) {
	fmt.Fprintln(p.Out, title)
	for i, opt := range options {
		mark := " "
		if i == defaultIdx {
			mark = "*"
		}
		fmt.Fprintf(p.Out, "  %s %2d) %s\n", mark, i+1, opt)
	}
	for {
		ans, err := p.line(fmt.Sprintf("Escolha [1-%d, Enter=%d]: ", len(options), defaultIdx+1))
		if err != nil {
			return defaultIdx, err
		}
		if ans == "" {
			return defaultIdx, nil
		}
		n, parseErr := strconv.Atoi(ans)
		if parseErr != nil || n < 1 || n > len(options) {
			fmt.Fprintf(p.Out, "  Digite um número entre 1 e %d.\n", len(options))
			continue
		}
		return n - 1, nil
	}
}

// MultiSelect permite alternar itens digitando números separados por espaço/vírgula
// ("a"/"t" marca todos, "n" desmarca todos, Enter confirma).
func (p *Prompter) MultiSelect(title string, items []string, selected []bool) ([]bool, error) {
	return p.MultiSelectColumns(title, items, selected, 1)
}

// MultiSelectColumns exibe os itens em múltiplas colunas alinhadas (leitura vertical por coluna).
func (p *Prompter) MultiSelectColumns(title string, items []string, selected []bool, cols int) ([]bool, error) {
	if cols < 1 {
		cols = 1
	}
	if len(items) < 6 {
		cols = 1
	}
	state := make([]bool, len(items))
	copy(state, selected)

	// Calcula largura de cada célula para alinhar colunas corretamente.
	maxItemLen := 0
	for _, it := range items {
		if n := len([]rune(it)); n > maxItemLen {
			maxItemLen = n
		}
	}
	// Prefixo: "  [x] 48) " -> 10 caracteres.
	cellWidth := maxItemLen + 2

	for {
		fmt.Fprintln(p.Out, title)
		if cols == 1 {
			for i, item := range items {
				mark := " "
				if state[i] {
					mark = "x"
				}
				fmt.Fprintf(p.Out, "  [%s] %2d) %s\n", mark, i+1, item)
			}
		} else {
			rows := (len(items) + cols - 1) / cols
			for r := 0; r < rows; r++ {
				var line strings.Builder
				for c := 0; c < cols; c++ {
					idx := c*rows + r
					if idx >= len(items) {
						continue
					}
					mark := " "
					if state[idx] {
						mark = "x"
					}
					pad := cellWidth
					if c == cols-1 {
						pad = 0
					}
					fmt.Fprintf(&line, "  [%s] %2d) %-*s", mark, idx+1, pad, items[idx])
				}
				fmt.Fprintln(p.Out, strings.TrimRight(line.String(), " "))
			}
		}
		ans, err := p.line("Números para alternar (ex.: 1 3 5), 't' todos, 'n' nenhum, Enter confirma: ")
		if err != nil {
			return state, err
		}
		ans = strings.ToLower(strings.TrimSpace(ans))
		if ans == "" {
			return state, nil
		}
		if ans == "t" || ans == "a" || ans == "todos" {
			for i := range state {
				state[i] = true
			}
			continue
		}
		if ans == "n" || ans == "nenhum" {
			for i := range state {
				state[i] = false
			}
			continue
		}
		parts := strings.FieldsFunc(ans, func(r rune) bool {
			return r == ' ' || r == ',' || r == ';'
		})
		for _, part := range parts {
			n, parseErr := strconv.Atoi(part)
			if parseErr == nil && n >= 1 && n <= len(state) {
				state[n-1] = !state[n-1]
			}
		}
	}
}

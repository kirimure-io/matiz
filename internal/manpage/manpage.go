// Package manpage gera a página de manual troff/roff (matiz.1) em Go puro.
package manpage

import (
	"fmt"
	"strings"
)

// Generate retorna o conteúdo da página de manual matiz(1) para a versão informada.
func Generate(version string) string {
	v := strings.TrimSpace(version)
	if v == "" {
		v = "dev"
	}
	return fmt.Sprintf(`.TH MATIZ 1 "" "Matiz %s" "Manual do Usuário"
.SH NOME
matiz \- paleta tropical baiana circadiana, auditoria WCAG/OKLCH/OLED e ajuste solar offline
.SH SINOPSE
.B matiz
.I comando
.RI [ opções ]
.SH DESCRIÇÃO
.B matiz
é um binário único em Go (100%% stdlib, zero dependências externas) que embute a fonte única da paleta
(\fIpalette/matiz.toml\fR) com quatro variantes circadianas: \fBalvorada\fR, \fBdia\fR, \fBentardecer\fR e \fBnoite\fR.
.PP
Ele oferece instalação interativa (TUI), reconciliação declarativa baseada no nascer e pôr do sol (100%% offline),
auditoria automática WCAG 2.1 / OKLCH / OLED, geração determinística de temas e scripts de autocomplete para shells.
.SH COMANDOS
.TP
.B install \fR[\fB--dry-run\fR] [\fB--themes-dir\fR \fIcaminho\fR]
Abre o instalador interativo TUI em 6 etapas (variantes, ferramentas, cópia ou symlink, blocos demarcados e timer solar).
.TP
.B uninstall \fR[\fB--dry-run\fR]
Remove temas instalados, blocos demarcados e o timer solar (preservando backups \fI.bak\fR).
.TP
.B apply \fIvariante\fR \fR[\fB--dry-run\fR] [\fB--no-notify\fR] [\fB--log-level\fR \fInível\fR] [\fB--delay\fR \fIhoras|indefinite|0\fR]
Aplica imediatamente uma das variantes (\fBalvorada\fR, \fBdia\fR, \fBentardecer\fR ou \fBnoite\fR).
Em terminal interativo, pergunta se deseja adiar a sincronização automática por X horas ou indefinidamente.
.TP
.B status \fR[\fB--json\fR]
Exibe variante ativa, recomendada, horários do nascer/pôr do sol, convergência e \fBlog_level\fR.
.TP
.B sync \fR[\fB--no-notify\fR] [\fB--log-level\fR \fInível\fR] [\fB--dry-run\fR] [\fB--force\fR]
Reconcilia as ferramentas configuradas conforme o horário solar local e \fI~/.config/matiz/config.json\fR.
Use \fB--force\fR para ignorar uma pausa de sincronização automática e reconciliar imediatamente.
.TP
.B audit \fR[\fB--json\fR]
Executa todas as verificações de contraste WCAG 2.1, ergonomia OLED e harmonia OKLCH nas 4 variantes.
.TP
.B doctor \fR[\fB--json\fR]
Diagnostica configuração, convergência, ferramentas instaladas, timer \fBsystemd --user\fR, sessão gráfica e autocomplete do shell.
.TP
.B preview
Exibe uma prévia truecolor ANSI das 4 variantes circadianas no terminal (respeita \fBNO_COLOR\fR).
.TP
.B build \fR[\fB--out\fR \fIdiretório\fR]
Gera todos os arquivos de tema em \fIthemes/\fR e a vitrine HTML em \fIdocs/\fR.
.TP
.B export --format \fIferramenta\fR \fR[\fB--variant\fR \fIvariante\fR]
Exporta o tema de uma ferramenta e variante diretamente para stdout.
.TP
.B completion \fIshell\fR
Gera script de autocomplete para \fBbash\fR, \fBzsh\fR, \fBfish\fR ou \fBpowershell\fR.
.TP
.B man
Exibe esta página de manual em formato roff.
.TP
.B version
Exibe a versão do binário.
.TP
.B help
Exibe a ajuda resumida da linha de comando.
.SH CONFIGURAÇÃO
O arquivo \fI~/.config/matiz/config.json\fR define o estado desejado: localidade (\fBlocation\fR),
modo de instalação (\fBinstall_mode\fR), ferramentas ativas (\fBtools\fR), edição de blocos (\fBedit_configs\fR),
notificações (\fBnotify_hydration\fR), hook pós-troca (\fBon_switch\fR) e verbosidade (\fBlog_level\fR:
\fBerror\fR, \fBwarn\fR, \fBinfo\fR ou \fBdebug\fR).
.PP
Quando \fBconfig.json\fR é alterado ou o binário é atualizado, a próxima execução de \fBmatiz sync\fR
reconcilia automaticamente os temas e grava a assinatura em \fI~/.config/matiz/state.json\fR.
.SH ARQUIVOS
.TP
.I ~/.config/matiz/config.json
Configuração principal do usuário.
.TP
.I ~/.config/matiz/state.json
Estado observado e assinatura (\fBconfig_hash\fR) da última reconciliação.
.TP
.I ~/.config/matiz/current
Nome da variante circadiana ativa em texto simples.
.TP
.I ~/.config/systemd/user/matiz-solar.service, matiz-solar.timer
Unidades \fBsystemd --user\fR instaladas no Linux para ajuste automático a cada 5 minutos.
.SH AMBIENTE
.TP
.B XDG_CONFIG_HOME
Sobrescreve o diretório base de configuração (padrão: \fI~/.config\fR).
.TP
.B DISPLAY, WAYLAND_DISPLAY, DBUS_SESSION_BUS_ADDRESS, XDG_CURRENT_DESKTOP
Repassadas via \fBPassEnvironment\fR ao serviço \fBsystemd --user\fR para notificações e troca automática no KDE Plasma 6.
.SH EXEMPLOS
.EX
matiz install
matiz apply noite
matiz status
matiz sync --dry-run --log-level debug
matiz export ghostty --variant alvorada
matiz completion zsh
matiz uninstall
.EE
.SH VEJA TAMBÉM
.UR https://matiz.kirimure.io
Vitrine interativa do Matiz
.UE
.br
.UR https://github.com/kirimure/matiz
Repositório oficial e documentação completa
.UE
.SH LICENÇA
Licença MIT \(co 2026 kirimure.io.
`, v)
}

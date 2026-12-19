# Integração com a Comunidade (Base16 & Base24)

A paleta **Matiz** já nasce compatível com os padrões abertos **Base16** e **Base24**. Isso significa que você não precisa esperar um gerador nativo para usar as quatro variantes circadianas (*Alvorada*, *Dia*, *Entardecer* e *Noite*) no seu gerenciador de janelas, navegador, editor ou sistema inteiro.

Os arquivos já gerados ficam prontos no repositório:

- **Base16**: `themes/base16/matiz-alvorada.yaml`, `matiz-dia.yaml`, `matiz-entardecer.yaml`, `matiz-noite.yaml`
- **Base24**: `themes/base24/matiz-alvorada.yaml`, `matiz-dia.yaml`, `matiz-entardecer.yaml`, `matiz-noite.yaml`

---

## `tinted-theming`

O ecossistema [tinted-theming](https://github.com/tinted-theming) é o sucessor oficial do Base16/Base24 e oferece suporte a dezenas de ferramentas (via `tinty`, `tinted-shell`, `tinted-vim`, entre outras).

Para usar os esquemas Matiz localmente com o `tinty` ou ferramentas compatíveis:

1. Copie os arquivos YAML desejados para a pasta de esquemas customizados da sua ferramenta (por exemplo, `~/.local/share/tinted-theming/tinty/repos/schemes/base16/` e `.../base24/`).
2. Ou aponte seu gerador de templates diretamente para o arquivo:
   ```bash
   # Exemplo com o esquema Base16 Noite
   cp themes/base16/matiz-*.yaml ~/.local/share/tinted-theming/schemes/base16/
   cp themes/base24/matiz-*.yaml ~/.local/share/tinted-theming/schemes/base24/
   ```
3. Caso queira submeter a paleta oficialmente para o catálogo da comunidade, os arquivos em `themes/base16/` e `themes/base24/` já seguem o formato esperado (slots `base00`–`base0F` e `base10`–`base17`).

---

## `stylix` (NixOS & Home Manager)

No **NixOS** (ou **Home Manager**), o [Stylix](https://github.com/nix-community/stylix) aplica um esquema Base16 de forma consistente em todo o sistema — GTK, Qt, terminais, Neovim, barras de status e mais.

Você pode apontar `stylix.base16Scheme` diretamente para o arquivo YAML da variante que preferir:

```nix
{ pkgs, ... }:
{
  stylix = {
    enable = true;
    # Escolha: matiz-alvorada.yaml, matiz-dia.yaml, matiz-entardecer.yaml ou matiz-noite.yaml
    base16Scheme = ./caminho/para/matiz/themes/base16/matiz-noite.yaml;
    polarity = "dark"; # use "light" para alvorada e dia
  };
}
```

Se você usa **Flakes** e prefere puxar diretamente do repositório:

```nix
stylix.base16Scheme = "${inputs.matiz}/themes/base16/matiz-noite.yaml";
```

Para variantes claras (*Alvorada* e *Dia*), ajuste `polarity = "light";`. Para *Entardecer* e *Noite*, mantenha `polarity = "dark";`.

---

## `flavours`

O [flavours](https://github.com/Misterio77/flavours) é um gerenciador simples e rápido de temas Base16 ideal para dotfiles e trocas dinâmicas de claro/escuro ao longo do dia.

1. Copie os arquivos YAML para o diretório de esquemas do `flavours`:
   ```bash
   mkdir -p ~/.local/share/flavours/base16/schemes/matiz
   cp themes/base16/matiz-*.yaml ~/.local/share/flavours/base16/schemes/matiz/
   ```
2. Aplique qualquer variante:
   ```bash
   flavours apply matiz-noite
   # ou, durante o dia:
   flavours apply matiz-dia
   ```
3. Você também pode automatizar a troca circadiana combinando `flavours apply` com `cron` ou timers do `systemd` (*Alvorada* pela manhã, *Dia* ao meio-dia, *Entardecer* no fim da tarde e *Noite* à noite).

---

## Exportação sob medida para scripts e contribuições

Se você está escrevendo um script próprio, testando uma integração nova ou contribuindo com um novo formato para o Matiz, use o comando `export` da CLI para imprimir a paleta diretamente no formato desejado:

```bash
matiz export --format <formato> --variant <variante>
```

Por exemplo:

```bash
# Exporta a variante Noite em Base16 para usar em um pipe ou redirecionamento
matiz export --format base16 --variant noite > meu-matiz-noite.yaml

# Exporta a variante Alvorada em Base24
matiz export --format base24 --variant alvorada
```

Quer adicionar suporte nativo a uma nova ferramenta no repositório? Veja o guia [ADICIONAR-FERRAMENTA.md](ADICIONAR-FERRAMENTA.md) e abra uma contribuição!

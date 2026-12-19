# Conceitos, Filosofia e Ciência das Cores

A família **Matiz** nasceu do desejo de juntar o rigor silencioso do Solarized com o que se vê quando o dia vira na **Baía de Todos-os-Santos**: o dourado da tarde no Farol, o azul manso da maré, o branco morno da areia e o escuro calmo da noite sobre a água — a mesma alma visual que acompanha a [`kirimure.io`](https://kirimure.io).

---

## 1. Curva Circadiana em 4 Variantes

A maioria dos esquemas oferece apenas um par claro/escuro. No uso real ao longo do dia, a transição entre luz plena e noite costuma causar desconforto visual. O Matiz divide o dia em **4 momentos naturais**:

| Variante | Janela sugerida | Base (`bg`) | Temperatura & intenção |
| :--- | :---: | :---: | :--- |
| **Alvorada** | `05:30–09:30` | `#f7efe4` *(Areia Suave)* | Clara e quente. Reduz o impacto da luz azul nos olhos que acabaram de acordar. |
| **Dia** | `09:30–16:30` | `#f5f4f0` *(Crista da Onda)* | Clara e nítida. Espelha o modo claro de `kirimure.io` com brancos suaves. |
| **Entardecer** | `16:30–20:00` | `#202830` *(Ardósia crepuscular)* | Escura, mais amena e quente. Tinta creme-areia (`#e0d6c6`) para aliviar o cansaço do fim de tarde. |
| **Noite** | `20:00–05:30` | `#121e2a` *(Noite Profunda)* | Escura profunda. Espelha o modo escuro de `kirimure.io`, com texto luar suavizado. |

---

## 2. Ergonomia para Monitores OLED

Telas OLED têm contraste praticamente infinito e subpixels autônomos — o que torna erros comuns de paleta muito mais cansativos do que em LCD:

- **Sem `#000000` nem `#ffffff` puro nas bases**:
  - Preto absoluto (`#000000`) provoca *black smear* e halo agressivo em torno de texto claro.
  - Branco absoluto (`#ffffff`) gera brilho excessivo e fadiga visual (no modo *Dia*, `#ffffff` *Renda* é reservado apenas para pequenos cartões elevados).
- **Contraste principal na faixa de conforto (9.5:1 a 13.6:1)**:
  - No *Noite*, em vez de texto `#f5f8fa` (que chegaria a ~16.5:1 e causa *halation* / brilho em volta das letras), o texto principal usa `#d2dde5` (**12.22:1**).
- **Teto de croma em OKLCH (`C ≤ 0.14`)**:
  - Cores neon saturadas causam *fringing* nos subpixels de painéis OLED/QD-OLED. Todos os 8 destaques tropicais permanecem vibrantes, mas sem exagero de saturação.

---

## 3. Equilíbrio Perceptual (Solarized + OKLCH)

O segredo do Solarized é que nenhuma cor de destaque "grita" mais alto do que as outras. No Matiz, esse princípio é medido matematicamente no espaço **OKLCH**:

- Todos os 8 destaques ficam dentro de uma faixa estreita de luminosidade (`ΔL ≤ 0.11`):
  - **Alvorada / Dia**: `ΔL = 0.105`
  - **Entardecer**: `ΔL = 0.061`
  - **Noite**: `ΔL = 0.100`
- Todo destaque precisa passar **WCAG 2.1 AA (≥ 4.5:1)** sobre `bg` e também sobre painéis secundários (`bg_alt`, `≥ 4.2:1`).

---

## 4. Identidade Tropical, Praiana e Baiana

Cada um dos 8 acentos semânticos ocupa uma região distinta do círculo cromático e homenageia elementos de Salvador e do litoral brasileiro:

| Token | Papel Solarized | Claro (`alvorada` / `dia`) | Escuro (`entardecer` / `noite`) | Referência |
| :--- | :--- | :---: | :---: | :--- |
| `oceano` | Azul | `#2c4f6e` *(kirimure.io)* | `#72a2cc` / `#6496c2` *(kirimure.io)* | Baía de Todos-os-Santos e Atlântico |
| `lagoa` | Ciano | `#11696d` | `#56b6b2` | Mar de Itapuã e piscinas naturais |
| `coqueiro` | Verde | `#2e6945` | `#74b886` | Coqueiros da orla e Mata Atlântica |
| `farol` | Amarelo | `#825b18` *(texto AA)* | `#d3a859` *(kirimure.io)* | Pôr do sol no Farol da Barra |
| `dende` | Laranja | `#a34c24` | `#dc8a5b` | Azeite de dendê, caju e barro do Recôncavo |
| `pitanga` | Vermelho | `#a33e47` | `#df7c7e` | Pitanga madura e recifes de coral |
| `hibisco` | Magenta | `#913e68` | `#cf82ab` | Hibisco e buganvília do Carmo |
| `jacaranda` | Violeta | `#5d4d91` | `#a395d6` | Flor de jacarandá e açaí |

---

## 5. Arquitetura de Fonte Única

Todas as 76 saídas (terminais, editores, CLI/TUI, web, Base16/Base24, `index.html` e `ciencia.html`) são geradas a partir de [`palette/matiz.toml`](../palette/matiz.toml) por um binário único em Go, sem dependências externas. Isso garante consistência total entre todas as suas ferramentas.

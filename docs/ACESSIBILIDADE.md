# Acessibilidade e Auditoria de Contraste

Todas as 4 variantes do **Matiz** passam por verificação automática de contraste **WCAG 2.1**, harmonia perceptual **OKLCH** e limites de conforto para **OLED**.

Você pode reproduzir o relatório completo a qualquer momento com:

```bash
PYTHONPATH=src uv run --no-project python3 -m matiz.cli audit
```

---

## Critérios Auditados

| Verificação | Meta | Motivo |
| :--- | :--- | :--- |
| `oled:canvas` | Sem `#000000` nem `#ffffff` | Evita *black smear* e ofuscamento em OLED |
| `text:fg` | `9.5:1` a `13.6:1` | Contraste AAA confortável sem *halation* |
| `text:fg_muted` | `≥ 4.5:1` | WCAG 2.1 AA para texto secundário |
| `text:fg_subtle` | `≥ 4.0:1` | Comentários e metadados sempre legíveis |
| `accent:*` | `≥ 4.5:1` em `bg` e `≥ 4.2:1` em `bg_alt` | WCAG 2.1 AA em código e painéis laterais |
| `accent:*` (croma) | OKLCH `C ≤ 0.14` | Evita *fringing* de subpixels em OLED/QD-OLED |
| `harmony:L_spread` | `ΔL ≤ 0.11` | Mantém os 8 destaques perceptualmente equilibrados |

---

## Por que existem dois tons de `farol` (amarelo)?

O amarelo original de `kirimure.io` (`#d3a859`, *Pôr do Sol no Farol*) tem excelente contraste sobre fundos escuros (**6.76:1** no *Entardecer* e **7.64:1** no *Noite*), mas contraste baixo quando usado como *texto* sobre areia/branco claro.

Por isso, em **Alvorada** e **Dia**:
- **Destaques decorativos e de interface** (bordas, cursores, busca, indicadores) continuam usando o `#d3a859` exato de `kirimure.io`.
- **Texto e sintaxe** (`farol`) usam seu gêmeo escurecido **`#825b18`**, que preserva a mesma matriz dourada e entrega **5.33:1** (*Alvorada*) e **5.52:1** (*Dia*).

---

## Resumo dos Índices por Variante

| Variante | `fg / bg` | `fg_muted / bg` | `fg_subtle / bg` | Faixa dos 8 destaques (`bg`) | `ΔL` |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Alvorada** (`#f7efe4`) | `11.38:1` | `6.60:1` | `4.58:1` | `5.09:1` – `7.52:1` | `0.105` |
| **Dia** (`#f5f4f0`) | `13.29:1` | `6.84:1` | `4.82:1` | `5.28:1` – `7.79:1` | `0.105` |
| **Entardecer** (`#202830`) | `10.37:1` | `7.12:1` | `4.86:1` | `5.20:1` – `6.76:1` | `0.061` |
| **Noite** (`#121e2a`) | `12.22:1` | `8.45:1` | `5.42:1` | `5.37:1` – `7.64:1` | `0.100` |

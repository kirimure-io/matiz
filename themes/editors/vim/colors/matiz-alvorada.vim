" Matiz Alvorada — Nascer do Sol e Manhã — Areia Suave quente
" Horário: 05:30–09:30 | Colorscheme Vim clássico (sem Lua)

hi clear
if exists("syntax_on")
  syntax reset
endif

set background=light
let g:colors_name = "matiz-alvorada"

" Interface principal
hi Normal               guifg=#233340 guibg=#f7efe4 gui=NONE
hi NormalNC             guifg=#4a5568 guibg=#f7efe4 gui=NONE
hi Cursor               guifg=#f7efe4 guibg=#2c4f6e gui=NONE
hi CursorLine           guifg=NONE    guibg=#e8d4b8 gui=NONE
hi CursorColumn         guifg=NONE    guibg=#e8d4b8 gui=NONE
hi ColorColumn          guifg=NONE    guibg=#efe4d4 gui=NONE
hi LineNr               guifg=#606e7d guibg=#f7efe4 gui=NONE
hi CursorLineNr         guifg=#825b18 guibg=#e8d4b8 gui=bold
hi SignColumn           guifg=#606e7d guibg=#f7efe4 gui=NONE
hi Folded               guifg=#4a5568 guibg=#efe4d4 gui=italic
hi FoldColumn           guifg=#606e7d guibg=#f7efe4 gui=NONE
hi VertSplit            guifg=#d5c6b1 guibg=#f7efe4 gui=NONE
hi StatusLine           guifg=#233340 guibg=#efe4d4 gui=NONE
hi StatusLineNC         guifg=#606e7d guibg=#efe4d4 gui=NONE
hi TabLine              guifg=#4a5568 guibg=#efe4d4 gui=NONE
hi TabLineFill          guifg=NONE    guibg=#efe4d4 gui=NONE
hi TabLineSel           guifg=#f7efe4 guibg=#2c4f6e gui=bold
hi Pmenu                guifg=#233340 guibg=#efe4d4 gui=NONE
hi PmenuSel             guifg=#1a2a3a guibg=#dfd2bf gui=bold
hi PmenuSbar            guifg=NONE    guibg=#efe4d4 gui=NONE
hi PmenuThumb           guifg=NONE    guibg=#d5c6b1 gui=NONE
hi Visual               guifg=NONE    guibg=#dfd2bf gui=NONE
hi Search               guifg=#f7efe4 guibg=#d3a859 gui=NONE
hi IncSearch            guifg=#f7efe4 guibg=#a34c24 gui=bold
hi MatchParen           guifg=#825b18 guibg=#dfd2bf gui=bold
hi Directory            guifg=#2c4f6e guibg=NONE    gui=bold
hi Title                guifg=#2c4f6e guibg=NONE    gui=bold
hi ErrorMsg             guifg=#a33e47 guibg=NONE    gui=bold
hi WarningMsg           guifg=#825b18 guibg=NONE    gui=bold
hi MoreMsg              guifg=#2e6945 guibg=NONE    gui=NONE
hi NonText              guifg=#606e7d guibg=NONE    gui=NONE

" Sintaxe
hi Comment              guifg=#606e7d guibg=NONE    gui=italic
hi Constant             guifg=#a34c24 guibg=NONE    gui=NONE
hi String               guifg=#2e6945 guibg=NONE    gui=NONE
hi Character            guifg=#2e6945 guibg=NONE    gui=NONE
hi Number               guifg=#a34c24 guibg=NONE    gui=NONE
hi Boolean              guifg=#a34c24 guibg=NONE    gui=bold
hi Float                guifg=#a34c24 guibg=NONE    gui=NONE
hi Identifier           guifg=#233340 guibg=NONE    gui=NONE
hi Function             guifg=#2c4f6e guibg=NONE    gui=NONE
hi Statement            guifg=#913e68 guibg=NONE    gui=NONE
hi Conditional          guifg=#913e68 guibg=NONE    gui=NONE
hi Repeat               guifg=#913e68 guibg=NONE    gui=NONE
hi Label                guifg=#825b18 guibg=NONE    gui=NONE
hi Operator             guifg=#11696d guibg=NONE    gui=NONE
hi Keyword              guifg=#913e68 guibg=NONE    gui=NONE
hi Exception            guifg=#a33e47 guibg=NONE    gui=NONE
hi PreProc              guifg=#5d4d91 guibg=NONE    gui=NONE
hi Include              guifg=#5d4d91 guibg=NONE    gui=NONE
hi Define               guifg=#5d4d91 guibg=NONE    gui=NONE
hi Macro                guifg=#5d4d91 guibg=NONE    gui=NONE
hi Type                 guifg=#825b18 guibg=NONE    gui=NONE
hi StorageClass         guifg=#913e68 guibg=NONE    gui=NONE
hi Structure            guifg=#825b18 guibg=NONE    gui=NONE
hi Typedef              guifg=#825b18 guibg=NONE    gui=NONE
hi Special              guifg=#11696d guibg=NONE    gui=NONE
hi SpecialChar          guifg=#a34c24 guibg=NONE    gui=NONE
hi Delimiter            guifg=#4a5568 guibg=NONE    gui=NONE
hi Underlined           guifg=#2c4f6e guibg=NONE    gui=underline
hi Todo                 guifg=#f7efe4 guibg=#825b18 gui=bold
hi Error                guifg=#a33e47 guibg=NONE    gui=bold

" Diff
hi DiffAdd              guifg=NONE    guibg=#dbdcce gui=NONE
hi DiffChange           guifg=NONE    guibg=#e7dac7 gui=NONE
hi DiffDelete           guifg=#a33e47 guibg=#ebd6ce gui=NONE
hi DiffText             guifg=NONE    guibg=#dfd2bf gui=bold

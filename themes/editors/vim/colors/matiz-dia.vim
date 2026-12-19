" Matiz Dia — Luz Plena do Dia — Crista da Onda nítida
" Horário: 09:30–16:30 | Colorscheme Vim clássico (sem Lua)

hi clear
if exists("syntax_on")
  syntax reset
endif

set background=light
let g:colors_name = "matiz-dia"

" Interface principal
hi Normal               guifg=#1a2a3a guibg=#f5f4f0 gui=NONE
hi NormalNC             guifg=#4a5568 guibg=#f5f4f0 gui=NONE
hi Cursor               guifg=#f5f4f0 guibg=#2c4f6e gui=NONE
hi CursorLine           guifg=NONE    guibg=#dce5e8 gui=NONE
hi CursorColumn         guifg=NONE    guibg=#dce5e8 gui=NONE
hi ColorColumn          guifg=NONE    guibg=#edf3f5 gui=NONE
hi LineNr               guifg=#5e6d7d guibg=#f5f4f0 gui=NONE
hi CursorLineNr         guifg=#7f5d14 guibg=#dce5e8 gui=bold
hi SignColumn           guifg=#5e6d7d guibg=#f5f4f0 gui=NONE
hi Folded               guifg=#4a5568 guibg=#edf3f5 gui=italic
hi FoldColumn           guifg=#5e6d7d guibg=#f5f4f0 gui=NONE
hi VertSplit            guifg=#cbd7dc guibg=#f5f4f0 gui=NONE
hi StatusLine           guifg=#1a2a3a guibg=#edf3f5 gui=NONE
hi StatusLineNC         guifg=#5e6d7d guibg=#edf3f5 gui=NONE
hi TabLine              guifg=#4a5568 guibg=#edf3f5 gui=NONE
hi TabLineFill          guifg=NONE    guibg=#edf3f5 gui=NONE
hi TabLineSel           guifg=#f5f4f0 guibg=#2c4f6e gui=bold
hi Pmenu                guifg=#1a2a3a guibg=#edf3f5 gui=NONE
hi PmenuSel             guifg=#121e2a guibg=#cddae0 gui=bold
hi PmenuSbar            guifg=NONE    guibg=#edf3f5 gui=NONE
hi PmenuThumb           guifg=NONE    guibg=#cbd7dc gui=NONE
hi Visual               guifg=NONE    guibg=#cddae0 gui=NONE
hi Search               guifg=#f5f4f0 guibg=#d3a859 gui=NONE
hi IncSearch            guifg=#f5f4f0 guibg=#9f501a gui=bold
hi MatchParen           guifg=#7f5d14 guibg=#cddae0 gui=bold
hi Directory            guifg=#2c4f6e guibg=NONE    gui=bold
hi Title                guifg=#2c4f6e guibg=NONE    gui=bold
hi ErrorMsg             guifg=#a33e47 guibg=NONE    gui=bold
hi WarningMsg           guifg=#825b18 guibg=NONE    gui=bold
hi MoreMsg              guifg=#2e6945 guibg=NONE    gui=NONE
hi NonText              guifg=#5e6d7d guibg=NONE    gui=NONE

" Sintaxe
hi Comment              guifg=#5e6d7d guibg=NONE    gui=italic
hi Constant             guifg=#9f501a guibg=NONE    gui=NONE
hi String               guifg=#2e6945 guibg=NONE    gui=NONE
hi Character            guifg=#2e6945 guibg=NONE    gui=NONE
hi Number               guifg=#9f501a guibg=NONE    gui=NONE
hi Boolean              guifg=#9f501a guibg=NONE    gui=bold
hi Float                guifg=#9f501a guibg=NONE    gui=NONE
hi Identifier           guifg=#1a2a3a guibg=NONE    gui=NONE
hi Function             guifg=#2c4f6e guibg=NONE    gui=NONE
hi Statement            guifg=#8c3e75 guibg=NONE    gui=NONE
hi Conditional          guifg=#8c3e75 guibg=NONE    gui=NONE
hi Repeat               guifg=#8c3e75 guibg=NONE    gui=NONE
hi Label                guifg=#7f5d14 guibg=NONE    gui=NONE
hi Operator             guifg=#11696d guibg=NONE    gui=NONE
hi Keyword              guifg=#8c3e75 guibg=NONE    gui=NONE
hi Exception            guifg=#a63d49 guibg=NONE    gui=NONE
hi PreProc              guifg=#5d4d91 guibg=NONE    gui=NONE
hi Include              guifg=#5d4d91 guibg=NONE    gui=NONE
hi Define               guifg=#5d4d91 guibg=NONE    gui=NONE
hi Macro                guifg=#5d4d91 guibg=NONE    gui=NONE
hi Type                 guifg=#7f5d14 guibg=NONE    gui=NONE
hi StorageClass         guifg=#8c3e75 guibg=NONE    gui=NONE
hi Structure            guifg=#7f5d14 guibg=NONE    gui=NONE
hi Typedef              guifg=#7f5d14 guibg=NONE    gui=NONE
hi Special              guifg=#11696d guibg=NONE    gui=NONE
hi SpecialChar          guifg=#9f501a guibg=NONE    gui=NONE
hi Delimiter            guifg=#4a5568 guibg=NONE    gui=NONE
hi Underlined           guifg=#2c4f6e guibg=NONE    gui=underline
hi Todo                 guifg=#f5f4f0 guibg=#7f5d14 gui=bold
hi Error                guifg=#a33e47 guibg=NONE    gui=bold

" Diff
hi DiffAdd              guifg=NONE    guibg=#d9e1d8 gui=NONE
hi DiffChange           guifg=NONE    guibg=#e5dfd2 gui=NONE
hi DiffDelete           guifg=#a63d49 guibg=#eadbd8 gui=NONE
hi DiffText             guifg=NONE    guibg=#cddae0 gui=bold

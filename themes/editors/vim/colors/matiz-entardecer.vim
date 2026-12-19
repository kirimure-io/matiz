" Matiz Entardecer — Final de Tarde e Pôr do Sol — Ardósia crepuscular quente
" Horário: 16:30–20:00 | Colorscheme Vim clássico (sem Lua)

hi clear
if exists("syntax_on")
  syntax reset
endif

set background=dark
let g:colors_name = "matiz-entardecer"

" Interface principal
hi Normal               guifg=#e0d6c6 guibg=#202830 gui=NONE
hi NormalNC             guifg=#bcb2a2 guibg=#202830 gui=NONE
hi Cursor               guifg=#202830 guibg=#d3a859 gui=NONE
hi CursorLine           guifg=NONE    guibg=#2d3945 gui=NONE
hi CursorColumn         guifg=NONE    guibg=#2d3945 gui=NONE
hi ColorColumn          guifg=NONE    guibg=#28323c gui=NONE
hi LineNr               guifg=#8c949d guibg=#202830 gui=NONE
hi CursorLineNr         guifg=#d3a859 guibg=#2d3945 gui=bold
hi SignColumn           guifg=#8c949d guibg=#202830 gui=NONE
hi Folded               guifg=#bcb2a2 guibg=#28323c gui=italic
hi FoldColumn           guifg=#8c949d guibg=#202830 gui=NONE
hi VertSplit            guifg=#3d4a57 guibg=#202830 gui=NONE
hi StatusLine           guifg=#e0d6c6 guibg=#28323c gui=NONE
hi StatusLineNC         guifg=#8c949d guibg=#28323c gui=NONE
hi TabLine              guifg=#bcb2a2 guibg=#28323c gui=NONE
hi TabLineFill          guifg=NONE    guibg=#28323c gui=NONE
hi TabLineSel           guifg=#202830 guibg=#72a2cc gui=bold
hi Pmenu                guifg=#e0d6c6 guibg=#28323c gui=NONE
hi PmenuSel             guifg=#efe7da guibg=#394856 gui=bold
hi PmenuSbar            guifg=NONE    guibg=#28323c gui=NONE
hi PmenuThumb           guifg=NONE    guibg=#3d4a57 gui=NONE
hi Visual               guifg=NONE    guibg=#394856 gui=NONE
hi Search               guifg=#202830 guibg=#d3a859 gui=NONE
hi IncSearch            guifg=#202830 guibg=#dc8a5b gui=bold
hi MatchParen           guifg=#d3a859 guibg=#394856 gui=bold
hi Directory            guifg=#72a2cc guibg=NONE    gui=bold
hi Title                guifg=#72a2cc guibg=NONE    gui=bold
hi ErrorMsg             guifg=#df7c7e guibg=NONE    gui=bold
hi WarningMsg           guifg=#d3a859 guibg=NONE    gui=bold
hi MoreMsg              guifg=#74b886 guibg=NONE    gui=NONE
hi NonText              guifg=#8c949d guibg=NONE    gui=NONE

" Sintaxe
hi Comment              guifg=#8c949d guibg=NONE    gui=italic
hi Constant             guifg=#dc8a5b guibg=NONE    gui=NONE
hi String               guifg=#74b886 guibg=NONE    gui=NONE
hi Character            guifg=#74b886 guibg=NONE    gui=NONE
hi Number               guifg=#dc8a5b guibg=NONE    gui=NONE
hi Boolean              guifg=#dc8a5b guibg=NONE    gui=bold
hi Float                guifg=#dc8a5b guibg=NONE    gui=NONE
hi Identifier           guifg=#e0d6c6 guibg=NONE    gui=NONE
hi Function             guifg=#72a2cc guibg=NONE    gui=NONE
hi Statement            guifg=#cf82ab guibg=NONE    gui=NONE
hi Conditional          guifg=#cf82ab guibg=NONE    gui=NONE
hi Repeat               guifg=#cf82ab guibg=NONE    gui=NONE
hi Label                guifg=#d3a859 guibg=NONE    gui=NONE
hi Operator             guifg=#56b6b2 guibg=NONE    gui=NONE
hi Keyword              guifg=#cf82ab guibg=NONE    gui=NONE
hi Exception            guifg=#df7c7e guibg=NONE    gui=NONE
hi PreProc              guifg=#a395d6 guibg=NONE    gui=NONE
hi Include              guifg=#a395d6 guibg=NONE    gui=NONE
hi Define               guifg=#a395d6 guibg=NONE    gui=NONE
hi Macro                guifg=#a395d6 guibg=NONE    gui=NONE
hi Type                 guifg=#d3a859 guibg=NONE    gui=NONE
hi StorageClass         guifg=#cf82ab guibg=NONE    gui=NONE
hi Structure            guifg=#d3a859 guibg=NONE    gui=NONE
hi Typedef              guifg=#d3a859 guibg=NONE    gui=NONE
hi Special              guifg=#56b6b2 guibg=NONE    gui=NONE
hi SpecialChar          guifg=#dc8a5b guibg=NONE    gui=NONE
hi Delimiter            guifg=#bcb2a2 guibg=NONE    gui=NONE
hi Underlined           guifg=#72a2cc guibg=NONE    gui=underline
hi Todo                 guifg=#202830 guibg=#d3a859 gui=bold
hi Error                guifg=#df7c7e guibg=NONE    gui=bold

" Diff
hi DiffAdd              guifg=NONE    guibg=#2c3c3c gui=NONE
hi DiffChange           guifg=NONE    guibg=#393a36 gui=NONE
hi DiffDelete           guifg=#df7c7e guibg=#3b343b gui=NONE
hi DiffText             guifg=NONE    guibg=#394856 gui=bold

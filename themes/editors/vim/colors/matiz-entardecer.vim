" Matiz Entardecer — Final de Tarde e Pôr do Sol — Ardósia crepuscular quente
" Horário: 16:30–20:00 | Colorscheme Vim clássico (sem Lua)

hi clear
if exists("syntax_on")
  syntax reset
endif

set background=dark
let g:colors_name = "matiz-entardecer"

" Interface principal
hi Normal               guifg=#e0d6c6 guibg=#1e262e gui=NONE
hi NormalNC             guifg=#bcb2a2 guibg=#1e262e gui=NONE
hi Cursor               guifg=#202830 guibg=#d3a859 gui=NONE
hi CursorLine           guifg=NONE    guibg=#28333e gui=NONE
hi CursorColumn         guifg=NONE    guibg=#28333e gui=NONE
hi ColorColumn          guifg=NONE    guibg=#252f39 gui=NONE
hi LineNr               guifg=#8c949d guibg=#1e262e gui=NONE
hi CursorLineNr         guifg=#d3a859 guibg=#28333e gui=bold
hi SignColumn           guifg=#8c949d guibg=#1e262e gui=NONE
hi Folded               guifg=#bcb2a2 guibg=#252f39 gui=italic
hi FoldColumn           guifg=#8c949d guibg=#1e262e gui=NONE
hi VertSplit            guifg=#3d4a57 guibg=#1e262e gui=NONE
hi StatusLine           guifg=#e0d6c6 guibg=#252f39 gui=NONE
hi StatusLineNC         guifg=#8c949d guibg=#252f39 gui=NONE
hi TabLine              guifg=#bcb2a2 guibg=#252f39 gui=NONE
hi TabLineFill          guifg=NONE    guibg=#252f39 gui=NONE
hi TabLineSel           guifg=#202830 guibg=#72a2cc gui=bold
hi Pmenu                guifg=#e0d6c6 guibg=#252f39 gui=NONE
hi PmenuSel             guifg=#efe7da guibg=#323f4d gui=bold
hi PmenuSbar            guifg=NONE    guibg=#252f39 gui=NONE
hi PmenuThumb           guifg=NONE    guibg=#3d4a57 gui=NONE
hi Visual               guifg=NONE    guibg=#323f4d gui=NONE
hi Search               guifg=#202830 guibg=#d3a859 gui=NONE
hi IncSearch            guifg=#202830 guibg=#e28b54 gui=bold
hi MatchParen           guifg=#d3a859 guibg=#323f4d gui=bold
hi Directory            guifg=#76a6cf guibg=NONE    gui=bold
hi Title                guifg=#76a6cf guibg=NONE    gui=bold
hi ErrorMsg             guifg=#df7c7e guibg=NONE    gui=bold
hi WarningMsg           guifg=#d3a859 guibg=NONE    gui=bold
hi MoreMsg              guifg=#74b886 guibg=NONE    gui=NONE
hi NonText              guifg=#8c949d guibg=NONE    gui=NONE

" Sintaxe
hi Comment              guifg=#8c949d guibg=NONE    gui=italic
hi Constant             guifg=#e28b54 guibg=NONE    gui=NONE
hi String               guifg=#74b886 guibg=NONE    gui=NONE
hi Character            guifg=#74b886 guibg=NONE    gui=NONE
hi Number               guifg=#e28b54 guibg=NONE    gui=NONE
hi Boolean              guifg=#e28b54 guibg=NONE    gui=bold
hi Float                guifg=#e28b54 guibg=NONE    gui=NONE
hi Identifier           guifg=#e0d6c6 guibg=NONE    gui=NONE
hi Function             guifg=#76a6cf guibg=NONE    gui=NONE
hi Statement            guifg=#d083be guibg=NONE    gui=NONE
hi Conditional          guifg=#d083be guibg=NONE    gui=NONE
hi Repeat               guifg=#d083be guibg=NONE    gui=NONE
hi Label                guifg=#d3a859 guibg=NONE    gui=NONE
hi Operator             guifg=#56b6b2 guibg=NONE    gui=NONE
hi Keyword              guifg=#d083be guibg=NONE    gui=NONE
hi Exception            guifg=#e57c84 guibg=NONE    gui=NONE
hi PreProc              guifg=#a395d6 guibg=NONE    gui=NONE
hi Include              guifg=#a395d6 guibg=NONE    gui=NONE
hi Define               guifg=#a395d6 guibg=NONE    gui=NONE
hi Macro                guifg=#a395d6 guibg=NONE    gui=NONE
hi Type                 guifg=#d3a859 guibg=NONE    gui=NONE
hi StorageClass         guifg=#d083be guibg=NONE    gui=NONE
hi Structure            guifg=#d3a859 guibg=NONE    gui=NONE
hi Typedef              guifg=#d3a859 guibg=NONE    gui=NONE
hi Special              guifg=#56b6b2 guibg=NONE    gui=NONE
hi SpecialChar          guifg=#e28b54 guibg=NONE    gui=NONE
hi Delimiter            guifg=#bcb2a2 guibg=NONE    gui=NONE
hi Underlined           guifg=#76a6cf guibg=NONE    gui=underline
hi Todo                 guifg=#202830 guibg=#d3a859 gui=bold
hi Error                guifg=#df7c7e guibg=NONE    gui=bold

" Diff
hi DiffAdd              guifg=NONE    guibg=#2a3a3a gui=NONE
hi DiffChange           guifg=NONE    guibg=#373834 gui=NONE
hi DiffDelete           guifg=#e57c84 guibg=#393239 gui=NONE
hi DiffText             guifg=NONE    guibg=#323f4d gui=bold

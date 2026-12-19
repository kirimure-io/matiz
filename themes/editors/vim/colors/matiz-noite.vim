" Matiz Noite — Noite — Oceano profundo Noite Profunda
" Horário: 20:00–05:30 | Colorscheme Vim clássico (sem Lua)

hi clear
if exists("syntax_on")
  syntax reset
endif

set background=dark
let g:colors_name = "matiz-noite"

" Interface principal
hi Normal               guifg=#d2dde5 guibg=#121e2a gui=NONE
hi NormalNC             guifg=#a8bac8 guibg=#121e2a gui=NONE
hi Cursor               guifg=#121e2a guibg=#d3a859 gui=NONE
hi CursorLine           guifg=NONE    guibg=#1c2d3e gui=NONE
hi CursorColumn         guifg=NONE    guibg=#1c2d3e gui=NONE
hi ColorColumn          guifg=NONE    guibg=#1a2a3a gui=NONE
hi LineNr               guifg=#7e95a8 guibg=#121e2a gui=NONE
hi CursorLineNr         guifg=#d3a859 guibg=#1c2d3e gui=bold
hi SignColumn           guifg=#7e95a8 guibg=#121e2a gui=NONE
hi Folded               guifg=#a8bac8 guibg=#1a2a3a gui=italic
hi FoldColumn           guifg=#7e95a8 guibg=#121e2a gui=NONE
hi VertSplit            guifg=#2d4459 guibg=#121e2a gui=NONE
hi StatusLine           guifg=#d2dde5 guibg=#1a2a3a gui=NONE
hi StatusLineNC         guifg=#7e95a8 guibg=#1a2a3a gui=NONE
hi TabLine              guifg=#a8bac8 guibg=#1a2a3a gui=NONE
hi TabLineFill          guifg=NONE    guibg=#1a2a3a gui=NONE
hi TabLineSel           guifg=#121e2a guibg=#6496c2 gui=bold
hi Pmenu                guifg=#d2dde5 guibg=#1a2a3a gui=NONE
hi PmenuSel             guifg=#f5f8fa guibg=#263c52 gui=bold
hi PmenuSbar            guifg=NONE    guibg=#1a2a3a gui=NONE
hi PmenuThumb           guifg=NONE    guibg=#2d4459 gui=NONE
hi Visual               guifg=NONE    guibg=#263c52 gui=NONE
hi Search               guifg=#121e2a guibg=#d3a859 gui=NONE
hi IncSearch            guifg=#121e2a guibg=#e28b54 gui=bold
hi MatchParen           guifg=#d3a859 guibg=#263c52 gui=bold
hi Directory            guifg=#76a6cf guibg=NONE    gui=bold
hi Title                guifg=#76a6cf guibg=NONE    gui=bold
hi ErrorMsg             guifg=#df7c7e guibg=NONE    gui=bold
hi WarningMsg           guifg=#d3a859 guibg=NONE    gui=bold
hi MoreMsg              guifg=#74b886 guibg=NONE    gui=NONE
hi NonText              guifg=#7e95a8 guibg=NONE    gui=NONE

" Sintaxe
hi Comment              guifg=#7e95a8 guibg=NONE    gui=italic
hi Constant             guifg=#e28b54 guibg=NONE    gui=NONE
hi String               guifg=#74b886 guibg=NONE    gui=NONE
hi Character            guifg=#74b886 guibg=NONE    gui=NONE
hi Number               guifg=#e28b54 guibg=NONE    gui=NONE
hi Boolean              guifg=#e28b54 guibg=NONE    gui=bold
hi Float                guifg=#e28b54 guibg=NONE    gui=NONE
hi Identifier           guifg=#d2dde5 guibg=NONE    gui=NONE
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
hi Delimiter            guifg=#a8bac8 guibg=NONE    gui=NONE
hi Underlined           guifg=#76a6cf guibg=NONE    gui=underline
hi Todo                 guifg=#121e2a guibg=#d3a859 gui=bold
hi Error                guifg=#df7c7e guibg=NONE    gui=bold

" Diff
hi DiffAdd              guifg=NONE    guibg=#203437 gui=NONE
hi DiffChange           guifg=NONE    guibg=#2d3131 gui=NONE
hi DiffDelete           guifg=#e57c84 guibg=#2f2b36 gui=NONE
hi DiffText             guifg=NONE    guibg=#263c52 gui=bold

;;; matiz-entardecer-theme.el --- Tema Matiz Entardecer para Emacs -*- lexical-binding: t; -*-
;; Gerado por Matiz — não edite manualmente.

;;; Commentary:
;; Variante circadiana Entardecer (16:30–20:00) da paleta Matiz (kirimure.io).

;;; Code:
(deftheme matiz-entardecer
  "Matiz Entardecer — Final de Tarde e Pôr do Sol — Ardósia crepuscular quente (16:30–20:00).")

(let ((class '((class color) (min-colors 89))))
  (custom-theme-set-faces 'matiz-entardecer
   `(default ((,class (:background "#1e262e" :foreground "#e0d6c6"))))
   `(cursor ((,class (:background "#d3a859" :foreground "#202830"))))
   `(region ((,class (:background "#323f4d" :extend t))))
   `(fringe ((,class (:background "#1e262e" :foreground "#8c949d"))))
   `(hl-line ((,class (:background "#28333e" :extend t))))
   `(line-number ((,class (:background "#1e262e" :foreground "#8c949d"))))
   `(line-number-current-line ((,class (:background "#28333e" :foreground "#e0d6c6" :weight bold))))
   `(vertical-border ((,class (:foreground "#3d4a57"))))
   `(mode-line ((,class (:background "#252f39" :foreground "#e0d6c6" :box (:line-width 1 :color "#3d4a57")))))
   `(mode-line-inactive ((,class (:background "#1e262e" :foreground "#8c949d" :box (:line-width 1 :color "#3d4a57")))))
   `(minibuffer-prompt ((,class (:foreground "#72a2cc" :weight bold))))
   `(isearch ((,class (:background "#d3a859" :foreground "#1e262e" :weight bold))))
   `(lazy-highlight ((,class (:background "#514a3a" :foreground "#efe7da"))))
   `(link ((,class (:foreground "#76a6cf" :underline t))))
   `(show-paren-match ((,class (:background "#324454" :foreground "#efe7da" :weight bold))))
   `(show-paren-mismatch ((,class (:background "#df7c7e" :foreground "#1e262e" :weight bold))))
   `(error ((,class (:foreground "#df7c7e" :weight bold))))
   `(warning ((,class (:foreground "#d3a859" :weight bold))))
   `(success ((,class (:foreground "#74b886" :weight bold))))
   `(font-lock-comment-face ((,class (:foreground "#8c949d" :slant italic))))
   `(font-lock-comment-delimiter-face ((,class (:foreground "#8c949d" :slant italic))))
   `(font-lock-doc-face ((,class (:foreground "#bcb2a2" :slant italic))))
   `(font-lock-string-face ((,class (:foreground "#74b886"))))
   `(font-lock-keyword-face ((,class (:foreground "#a395d6" :weight bold))))
   `(font-lock-builtin-face ((,class (:foreground "#56b6b2"))))
   `(font-lock-constant-face ((,class (:foreground "#e28b54"))))
   `(font-lock-function-name-face ((,class (:foreground "#76a6cf" :weight bold))))
   `(font-lock-variable-name-face ((,class (:foreground "#e57c84"))))
   `(font-lock-type-face ((,class (:foreground "#d3a859"))))
   `(font-lock-warning-face ((,class (:foreground "#d3a859" :weight bold))))
   `(diff-added ((,class (:background "#2c3d3c" :foreground "#74b886"))))
   `(diff-changed ((,class (:background "#3b3b35" :foreground "#d3a859"))))
   `(diff-removed ((,class (:background "#3d343b" :foreground "#df7c7e"))))
   `(org-level-1 ((,class (:foreground "#76a6cf" :weight bold))))
   `(org-level-2 ((,class (:foreground "#56b6b2" :weight bold))))
   `(org-level-3 ((,class (:foreground "#a395d6" :weight bold))))
   `(org-level-4 ((,class (:foreground "#d3a859" :weight bold))))
   ))

(provide-theme 'matiz-entardecer)
(provide 'matiz-entardecer-theme)
;;; matiz-entardecer-theme.el ends here

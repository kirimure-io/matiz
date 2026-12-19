;;; matiz-noite-theme.el --- Tema Matiz Noite para Emacs -*- lexical-binding: t; -*-
;; Gerado por Matiz — não edite manualmente.

;;; Commentary:
;; Variante circadiana Noite (20:00–05:30) da paleta Matiz (kirimure.io).

;;; Code:
(deftheme matiz-noite
  "Matiz Noite — Noite — Oceano profundo Noite Profunda (20:00–05:30).")

(let ((class '((class color) (min-colors 89))))
  (custom-theme-set-faces 'matiz-noite
   `(default ((,class (:background "#121e2a" :foreground "#d2dde5"))))
   `(cursor ((,class (:background "#d3a859" :foreground "#121e2a"))))
   `(region ((,class (:background "#263c52" :extend t))))
   `(fringe ((,class (:background "#121e2a" :foreground "#7e95a8"))))
   `(hl-line ((,class (:background "#1c2d3e" :extend t))))
   `(line-number ((,class (:background "#121e2a" :foreground "#7e95a8"))))
   `(line-number-current-line ((,class (:background "#1c2d3e" :foreground "#d2dde5" :weight bold))))
   `(vertical-border ((,class (:foreground "#2d4459"))))
   `(mode-line ((,class (:background "#1a2a3a" :foreground "#d2dde5" :box (:line-width 1 :color "#2d4459")))))
   `(mode-line-inactive ((,class (:background "#121e2a" :foreground "#7e95a8" :box (:line-width 1 :color "#2d4459")))))
   `(minibuffer-prompt ((,class (:foreground "#6496c2" :weight bold))))
   `(isearch ((,class (:background "#d3a859" :foreground "#121e2a" :weight bold))))
   `(lazy-highlight ((,class (:background "#484537" :foreground "#f5f8fa"))))
   `(link ((,class (:foreground "#76a6cf" :underline t))))
   `(show-paren-match ((,class (:background "#263b4e" :foreground "#f5f8fa" :weight bold))))
   `(show-paren-mismatch ((,class (:background "#df7c7e" :foreground "#121e2a" :weight bold))))
   `(error ((,class (:foreground "#df7c7e" :weight bold))))
   `(warning ((,class (:foreground "#d3a859" :weight bold))))
   `(success ((,class (:foreground "#74b886" :weight bold))))
   `(font-lock-comment-face ((,class (:foreground "#7e95a8" :slant italic))))
   `(font-lock-comment-delimiter-face ((,class (:foreground "#7e95a8" :slant italic))))
   `(font-lock-doc-face ((,class (:foreground "#a8bac8" :slant italic))))
   `(font-lock-string-face ((,class (:foreground "#74b886"))))
   `(font-lock-keyword-face ((,class (:foreground "#a395d6" :weight bold))))
   `(font-lock-builtin-face ((,class (:foreground "#56b6b2"))))
   `(font-lock-constant-face ((,class (:foreground "#e28b54"))))
   `(font-lock-function-name-face ((,class (:foreground "#76a6cf" :weight bold))))
   `(font-lock-variable-name-face ((,class (:foreground "#e57c84"))))
   `(font-lock-type-face ((,class (:foreground "#d3a859"))))
   `(font-lock-warning-face ((,class (:foreground "#d3a859" :weight bold))))
   `(diff-added ((,class (:background "#223739" :foreground "#74b886"))))
   `(diff-changed ((,class (:background "#313432" :foreground "#d3a859"))))
   `(diff-removed ((,class (:background "#332d37" :foreground "#df7c7e"))))
   `(org-level-1 ((,class (:foreground "#76a6cf" :weight bold))))
   `(org-level-2 ((,class (:foreground "#56b6b2" :weight bold))))
   `(org-level-3 ((,class (:foreground "#a395d6" :weight bold))))
   `(org-level-4 ((,class (:foreground "#d3a859" :weight bold))))
   ))

(provide-theme 'matiz-noite)
(provide 'matiz-noite-theme)
;;; matiz-noite-theme.el ends here

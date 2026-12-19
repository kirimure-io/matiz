;;; matiz-alvorada-theme.el --- Tema Matiz Alvorada para Emacs -*- lexical-binding: t; -*-
;; Gerado por Matiz — não edite manualmente.

;;; Commentary:
;; Variante circadiana Alvorada (05:30–09:30) da paleta Matiz (kirimure.io).

;;; Code:
(deftheme matiz-alvorada
  "Matiz Alvorada — Nascer do Sol e Manhã — Areia Suave quente (05:30–09:30).")

(let ((class '((class color) (min-colors 89))))
  (custom-theme-set-faces 'matiz-alvorada
   `(default ((,class (:background "#f7efe4" :foreground "#233340"))))
   `(cursor ((,class (:background "#2c4f6e" :foreground "#f7efe4"))))
   `(region ((,class (:background "#dfd2bf" :extend t))))
   `(fringe ((,class (:background "#f7efe4" :foreground "#606e7d"))))
   `(hl-line ((,class (:background "#e8d4b8" :extend t))))
   `(line-number ((,class (:background "#f7efe4" :foreground "#606e7d"))))
   `(line-number-current-line ((,class (:background "#e8d4b8" :foreground "#233340" :weight bold))))
   `(vertical-border ((,class (:foreground "#d5c6b1"))))
   `(mode-line ((,class (:background "#efe4d4" :foreground "#233340" :box (:line-width 1 :color "#d5c6b1")))))
   `(mode-line-inactive ((,class (:background "#f7efe4" :foreground "#606e7d" :box (:line-width 1 :color "#d5c6b1")))))
   `(minibuffer-prompt ((,class (:foreground "#2c4f6e" :weight bold))))
   `(isearch ((,class (:background "#7f5d14" :foreground "#f7efe4" :weight bold))))
   `(lazy-highlight ((,class (:background "#d5c6aa" :foreground "#1a2a3a"))))
   `(link ((,class (:foreground "#2c4f6e" :underline t))))
   `(show-paren-match ((,class (:background "#c6c9c8" :foreground "#1a2a3a" :weight bold))))
   `(show-paren-mismatch ((,class (:background "#a33e47" :foreground "#f7efe4" :weight bold))))
   `(error ((,class (:foreground "#a33e47" :weight bold))))
   `(warning ((,class (:foreground "#825b18" :weight bold))))
   `(success ((,class (:foreground "#2e6945" :weight bold))))
   `(font-lock-comment-face ((,class (:foreground "#606e7d" :slant italic))))
   `(font-lock-comment-delimiter-face ((,class (:foreground "#606e7d" :slant italic))))
   `(font-lock-doc-face ((,class (:foreground "#4a5568" :slant italic))))
   `(font-lock-string-face ((,class (:foreground "#2e6945"))))
   `(font-lock-keyword-face ((,class (:foreground "#5d4d91" :weight bold))))
   `(font-lock-builtin-face ((,class (:foreground "#11696d"))))
   `(font-lock-constant-face ((,class (:foreground "#9f501a"))))
   `(font-lock-function-name-face ((,class (:foreground "#2c4f6e" :weight bold))))
   `(font-lock-variable-name-face ((,class (:foreground "#a63d49"))))
   `(font-lock-type-face ((,class (:foreground "#7f5d14"))))
   `(font-lock-warning-face ((,class (:foreground "#825b18" :weight bold))))
   `(diff-added ((,class (:background "#d7dacb" :foreground "#2e6945"))))
   `(diff-changed ((,class (:background "#e4d7c3" :foreground "#825b18"))))
   `(diff-removed ((,class (:background "#ead3cb" :foreground "#a33e47"))))
   `(org-level-1 ((,class (:foreground "#2c4f6e" :weight bold))))
   `(org-level-2 ((,class (:foreground "#11696d" :weight bold))))
   `(org-level-3 ((,class (:foreground "#5d4d91" :weight bold))))
   `(org-level-4 ((,class (:foreground "#7f5d14" :weight bold))))
   ))

(provide-theme 'matiz-alvorada)
(provide 'matiz-alvorada-theme)
;;; matiz-alvorada-theme.el ends here

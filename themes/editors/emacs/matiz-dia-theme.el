;;; matiz-dia-theme.el --- Tema Matiz Dia para Emacs -*- lexical-binding: t; -*-
;; Gerado por Matiz — não edite manualmente.

;;; Commentary:
;; Variante circadiana Dia (09:30–16:30) da paleta Matiz (kirimure.io).

;;; Code:
(deftheme matiz-dia
  "Matiz Dia — Luz Plena do Dia — Crista da Onda nítida (09:30–16:30).")

(let ((class '((class color) (min-colors 89))))
  (custom-theme-set-faces 'matiz-dia
   `(default ((,class (:background "#f5f4f0" :foreground "#1a2a3a"))))
   `(cursor ((,class (:background "#2c4f6e" :foreground "#f5f4f0"))))
   `(region ((,class (:background "#cddae0" :extend t))))
   `(fringe ((,class (:background "#f5f4f0" :foreground "#5e6d7d"))))
   `(hl-line ((,class (:background "#dce5e8" :extend t))))
   `(line-number ((,class (:background "#f5f4f0" :foreground "#5e6d7d"))))
   `(line-number-current-line ((,class (:background "#dce5e8" :foreground "#1a2a3a" :weight bold))))
   `(vertical-border ((,class (:foreground "#cbd7dc"))))
   `(mode-line ((,class (:background "#edf3f5" :foreground "#1a2a3a" :box (:line-width 1 :color "#cbd7dc")))))
   `(mode-line-inactive ((,class (:background "#f5f4f0" :foreground "#5e6d7d" :box (:line-width 1 :color "#cbd7dc")))))
   `(minibuffer-prompt ((,class (:foreground "#2c4f6e" :weight bold))))
   `(isearch ((,class (:background "#7f5d14" :foreground "#f5f4f0" :weight bold))))
   `(lazy-highlight ((,class (:background "#d4cab2" :foreground "#121e2a"))))
   `(link ((,class (:foreground "#2c4f6e" :underline t))))
   `(show-paren-match ((,class (:background "#c5ccd1" :foreground "#121e2a" :weight bold))))
   `(show-paren-mismatch ((,class (:background "#a33e47" :foreground "#f5f4f0" :weight bold))))
   `(error ((,class (:foreground "#a33e47" :weight bold))))
   `(warning ((,class (:foreground "#825b18" :weight bold))))
   `(success ((,class (:foreground "#2e6945" :weight bold))))
   `(font-lock-comment-face ((,class (:foreground "#5e6d7d" :slant italic))))
   `(font-lock-comment-delimiter-face ((,class (:foreground "#5e6d7d" :slant italic))))
   `(font-lock-doc-face ((,class (:foreground "#4a5568" :slant italic))))
   `(font-lock-string-face ((,class (:foreground "#2e6945"))))
   `(font-lock-keyword-face ((,class (:foreground "#5d4d91" :weight bold))))
   `(font-lock-builtin-face ((,class (:foreground "#11696d"))))
   `(font-lock-constant-face ((,class (:foreground "#9f501a"))))
   `(font-lock-function-name-face ((,class (:foreground "#2c4f6e" :weight bold))))
   `(font-lock-variable-name-face ((,class (:foreground "#a63d49"))))
   `(font-lock-type-face ((,class (:foreground "#7f5d14"))))
   `(font-lock-warning-face ((,class (:foreground "#825b18" :weight bold))))
   `(diff-added ((,class (:background "#d5ded5" :foreground "#2e6945"))))
   `(diff-changed ((,class (:background "#e3dccd" :foreground "#825b18"))))
   `(diff-removed ((,class (:background "#e8d7d5" :foreground "#a33e47"))))
   `(org-level-1 ((,class (:foreground "#2c4f6e" :weight bold))))
   `(org-level-2 ((,class (:foreground "#11696d" :weight bold))))
   `(org-level-3 ((,class (:foreground "#5d4d91" :weight bold))))
   `(org-level-4 ((,class (:foreground "#7f5d14" :weight bold))))
   ))

(provide-theme 'matiz-dia)
(provide 'matiz-dia-theme)
;;; matiz-dia-theme.el ends here

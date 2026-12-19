#!/usr/bin/env bash
set -euo pipefail
# Instala o perfil Matiz Alvorada no GNOME Terminal via dconf
PROFILE_ID="5a1a0001-0001-4000-8000-5a1f0a000001"
PROFILE_PATH="/org/gnome/terminal/legacy/profiles:/:${PROFILE_ID}"
LIST_KEY="/org/gnome/terminal/legacy/profiles:/list"

CURRENT_LIST="$(dconf read "${LIST_KEY}" || echo "[]")"
if [[ "${CURRENT_LIST}" != *"${PROFILE_ID}"* ]]; then
  if [[ "${CURRENT_LIST}" == "[]" || -z "${CURRENT_LIST}" ]]; then
    dconf write "${LIST_KEY}" "['${PROFILE_ID}']"
  else
    UPDATED="${CURRENT_LIST%]}"
    dconf write "${LIST_KEY}" "${UPDATED}, '${PROFILE_ID}']"
  fi
fi

dconf write "${PROFILE_PATH}/visible-name" "'Matiz Alvorada'"
dconf write "${PROFILE_PATH}/use-theme-colors" "false"
dconf write "${PROFILE_PATH}/use-theme-transparency" "false"
dconf write "${PROFILE_PATH}/background-color" "'#f7efe4'"
dconf write "${PROFILE_PATH}/foreground-color" "'#233340'"
dconf write "${PROFILE_PATH}/cursor-colors-set" "true"
dconf write "${PROFILE_PATH}/cursor-background-color" "'#2c4f6e'"
dconf write "${PROFILE_PATH}/cursor-foreground-color" "'#f7efe4'"
dconf write "${PROFILE_PATH}/highlight-colors-set" "true"
dconf write "${PROFILE_PATH}/highlight-background-color" "'#dfd2bf'"
dconf write "${PROFILE_PATH}/highlight-foreground-color" "'#1a2a3a'"
dconf write "${PROFILE_PATH}/palette" "['#233340', '#a33e47', '#2e6945', '#825b18', '#2c4f6e', '#913e68', '#11696d', '#52606d', '#606e7d', '#b54b54', '#3a7d55', '#9c6f22', '#3b668d', '#a54d7a', '#197e83', '#334250']"
echo "Perfil Matiz Alvorada instalado (id: ${PROFILE_ID})"

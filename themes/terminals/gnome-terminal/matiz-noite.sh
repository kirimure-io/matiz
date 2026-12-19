#!/usr/bin/env bash
set -euo pipefail
# Instala o perfil Matiz Noite no GNOME Terminal via dconf
PROFILE_ID="5a1a0004-0004-4000-8000-5a1f0a000004"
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

dconf write "${PROFILE_PATH}/visible-name" "'Matiz Noite'"
dconf write "${PROFILE_PATH}/use-theme-colors" "false"
dconf write "${PROFILE_PATH}/use-theme-transparency" "false"
dconf write "${PROFILE_PATH}/background-color" "'#121e2a'"
dconf write "${PROFILE_PATH}/foreground-color" "'#d2dde5'"
dconf write "${PROFILE_PATH}/cursor-colors-set" "true"
dconf write "${PROFILE_PATH}/cursor-background-color" "'#d3a859'"
dconf write "${PROFILE_PATH}/cursor-foreground-color" "'#121e2a'"
dconf write "${PROFILE_PATH}/highlight-colors-set" "true"
dconf write "${PROFILE_PATH}/highlight-background-color" "'#263c52'"
dconf write "${PROFILE_PATH}/highlight-foreground-color" "'#f5f8fa'"
dconf write "${PROFILE_PATH}/palette" "['#0d1722', '#df7c7e', '#74b886', '#d3a859', '#6496c2', '#cf82ab', '#56b6b2', '#cbd5e1', '#6d8498', '#e89597', '#8dc89c', '#dfba74', '#7eb0da', '#db9bbc', '#72c7c3', '#f5f8fa']"
echo "Perfil Matiz Noite instalado (id: ${PROFILE_ID})"

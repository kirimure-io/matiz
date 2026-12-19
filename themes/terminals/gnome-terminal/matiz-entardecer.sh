#!/usr/bin/env bash
set -euo pipefail
# Instala o perfil Matiz Entardecer no GNOME Terminal via dconf
PROFILE_ID="5a1a0003-0003-4000-8000-5a1f0a000003"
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

dconf write "${PROFILE_PATH}/visible-name" "'Matiz Entardecer'"
dconf write "${PROFILE_PATH}/use-theme-colors" "false"
dconf write "${PROFILE_PATH}/use-theme-transparency" "false"
dconf write "${PROFILE_PATH}/background-color" "'#1e262e'"
dconf write "${PROFILE_PATH}/foreground-color" "'#e0d6c6'"
dconf write "${PROFILE_PATH}/cursor-colors-set" "true"
dconf write "${PROFILE_PATH}/cursor-background-color" "'#d3a859'"
dconf write "${PROFILE_PATH}/cursor-foreground-color" "'#202830'"
dconf write "${PROFILE_PATH}/highlight-colors-set" "true"
dconf write "${PROFILE_PATH}/highlight-background-color" "'#323f4d'"
dconf write "${PROFILE_PATH}/highlight-foreground-color" "'#efe7da'"
dconf write "${PROFILE_PATH}/palette" "['#171e24', '#df7c7e', '#74b886', '#d3a859', '#72a2cc', '#cf82ab', '#56b6b2', '#d5c9b6', '#7a8591', '#e89597', '#8dc89c', '#dfba74', '#89b4d9', '#db9bbc', '#72c7c3', '#efe7da']"
echo "Perfil Matiz Entardecer instalado (id: ${PROFILE_ID})"

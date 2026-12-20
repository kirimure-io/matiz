#!/bin/sh
# Smoke test e validação E2E do binário/pacote matiz em ambiente Linux limpo (usuário não-root).
set -eu

DISTRO_NAME="${1:-linux}"
SAFE_NAME="$(printf '%s' "${DISTRO_NAME}" | tr ':/' '--')"

run_all() {
  set -eu
  echo "=== [${DISTRO_NAME}] Preparando ambiente de teste ==="

  # Usa pacote .deb/.rpm em /dist se existir; caso contrário usa /out/matiz do builder.
  if command -v dpkg >/dev/null 2>&1 && ls /dist/*.deb >/dev/null 2>&1; then
    PKG="$(ls /dist/*.deb | head -n1)"
    echo "[${DISTRO_NAME}] Instalando pacote: ${PKG}"
    dpkg -i "${PKG}"
    test -f /usr/share/bash-completion/completions/matiz
    grep -q "_matiz_completions" /usr/share/bash-completion/completions/matiz
    test -f /usr/share/zsh/vendor-completions/_matiz
    grep -q "#compdef matiz" /usr/share/zsh/vendor-completions/_matiz
    test -f /usr/share/fish/vendor_completions.d/matiz.fish
    grep -q "complete -c matiz" /usr/share/fish/vendor_completions.d/matiz.fish
    test -f /usr/share/man/man1/matiz.1.gz
    gzip -t /usr/share/man/man1/matiz.1.gz
    test -f /usr/share/applications/io.kirimure.Matiz.desktop
    test -f /usr/share/icons/hicolor/scalable/apps/io.kirimure.Matiz.svg
  elif command -v rpm >/dev/null 2>&1 && ls /dist/*.rpm >/dev/null 2>&1; then
    PKG="$(ls /dist/*.rpm | head -n1)"
    echo "[${DISTRO_NAME}] Instalando pacote: ${PKG}"
    rpm -ivh "${PKG}"
    test -f /usr/share/bash-completion/completions/matiz
    grep -q "_matiz_completions" /usr/share/bash-completion/completions/matiz
    test -f /usr/share/zsh/site-functions/_matiz
    grep -q "#compdef matiz" /usr/share/zsh/site-functions/_matiz
    test -f /usr/share/fish/vendor_completions.d/matiz.fish
    grep -q "complete -c matiz" /usr/share/fish/vendor_completions.d/matiz.fish
    test -f /usr/share/man/man1/matiz.1.gz
    gzip -t /usr/share/man/man1/matiz.1.gz
    test -f /usr/share/applications/io.kirimure.Matiz.desktop
    test -f /usr/share/icons/hicolor/scalable/apps/io.kirimure.Matiz.svg
  elif [ -x /out/matiz ]; then
    echo "[${DISTRO_NAME}] Usando binário estático /out/matiz"
    cp /out/matiz /usr/local/bin/matiz
    chmod 0755 /usr/local/bin/matiz
  else
    echo "[${DISTRO_NAME}] ERRO: nenhum binário ou pacote encontrado." >&2
    return 1
  fi

  # Cria usuário não-root com ~/.config 0700 (mesmo cenário de desktop Ubuntu/Debian).
  if ! id matiztest >/dev/null 2>&1; then
    if command -v useradd >/dev/null 2>&1; then
      useradd -m -s /bin/sh matiztest
    else
      adduser -D -s /bin/sh matiztest
    fi
  fi

  mkdir -p /home/matiztest/.config
  chown -R matiztest:matiztest /home/matiztest
  chmod 0750 /home/matiztest
  chmod 0700 /home/matiztest/.config

  echo "=== [${DISTRO_NAME}] Executando smoke tests e instalador como matiztest ==="

  cat > /tmp/run_matiz_tests.sh <<EOF
#!/bin/sh
set -eu
DISTRO_NAME="${DISTRO_NAME}"
export HOME=/home/matiztest
export XDG_CONFIG_HOME=/home/matiztest/.config
EOF

  cat >> /tmp/run_matiz_tests.sh <<'EOF'
echo "-> matiz version: $(matiz version)"
matiz audit >/dev/null
matiz audit --json | grep -q '"passed": 64'
matiz status >/dev/null
matiz status --json | grep -q '"recommended"'
matiz doctor --json | grep -q '"checks"'
matiz preview | grep -q "Matiz Noite"
matiz man | grep -q ".TH MATIZ 1"
matiz export --format alacritty --variant alvorada | grep -q "Matiz"
matiz export ghostty --variant noite | grep -q "background"
matiz completion bash | grep -q "_matiz_completions"
matiz completion zsh | grep -q "#compdef matiz"

echo "--- [${DISTRO_NAME}] Cenário 1: instalador sem editar configs (detecção ativa) ---"
printf "s\na\n\n1\nn\n1\nn\ns\n" | matiz install
test -f /home/matiztest/.config/alacritty/themes/matiz-alvorada.toml
test -f /home/matiztest/.config/ghostty/themes/matiz-alvorada

echo "--- [${DISTRO_NAME}] Cenário 2: instalador editando todas as configs + apply noite ---"
printf "n\na\n\n1\ns\n1\nn\ns\n" | matiz install
matiz apply noite --no-notify

# Asserções reais pós-instalação e troca solar
grep -q "matiz-noite" /home/matiztest/.config/ghostty/config
grep -q "matiz-noite" /home/matiztest/.config/alacritty/alacritty.toml
test "$(cat /home/matiztest/.config/matiz/current)" = "noite"

echo "--- [${DISTRO_NAME}] Cenário 3: uninstall preserva arquivo sem bloco matiz ---"
matiz uninstall
if grep -q ">>> matiz >>>" /home/matiztest/.config/ghostty/config 2>/dev/null; then
  echo "ERRO: bloco matiz ainda presente após --uninstall" >&2
  exit 1
fi

echo "--- [${DISTRO_NAME}] Arquivos remanescentes em /home/matiztest ---"
find /home/matiztest -maxdepth 5 -type f | sort
EOF

  chmod 0755 /tmp/run_matiz_tests.sh

  if command -v runuser >/dev/null 2>&1; then
    runuser -u matiztest -- /tmp/run_matiz_tests.sh
  elif command -v su >/dev/null 2>&1; then
    su -s /bin/sh matiztest -c /tmp/run_matiz_tests.sh
  elif command -v setpriv >/dev/null 2>&1; then
    UID_M="$(id -u matiztest)"
    GID_M="$(id -g matiztest)"
    setpriv --reuid="${UID_M}" --regid="${GID_M}" --clear-groups /tmp/run_matiz_tests.sh
  elif chroot --userspec=matiztest:matiztest / /bin/true >/dev/null 2>&1; then
    chroot --userspec=matiztest:matiztest / /tmp/run_matiz_tests.sh
  else
    echo "[${DISTRO_NAME}] ERRO: nenhum utilitário (runuser/su/setpriv/chroot) disponível para trocar de usuário." >&2
    return 1
  fi

  echo "=== [${DISTRO_NAME}] OK ==="
}

set +e
( run_all ) > /tmp/distro.log 2>&1
RC=$?
set -e

cat /tmp/distro.log
if [ -d /logs ] && [ -w /logs ]; then
  cp /tmp/distro.log "/logs/matiz-test-${SAFE_NAME}.log"
fi

exit "${RC}"

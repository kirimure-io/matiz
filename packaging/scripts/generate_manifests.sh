#!/usr/bin/env bash
set -euo pipefail

# Uso: generate_manifests.sh <version> <tag> <owner/repo> <checksums.txt> <out_dir>
VERSION="${1:?version obrigatória (ex.: 0.1.0)}"
TAG="${2:?tag obrigatória (ex.: v0.1.0)}"
REPO="${3:?owner/repo obrigatório}"
CHECKSUMS="${4:?caminho para checksums.txt obrigatório}"
OUT_DIR="${5:?diretório de saída obrigatório}"

mkdir -p "${OUT_DIR}/chocolatey/tools"

sha_for() {
  local fname="$1"
  awk -v f="${fname}" '$2 == f { print $1 }' "${CHECKSUMS}"
}

LINUX_AMD64="matiz_${VERSION}_linux_amd64.tar.gz"
LINUX_ARM64="matiz_${VERSION}_linux_arm64.tar.gz"
DARWIN_AMD64="matiz_${VERSION}_darwin_amd64.tar.gz"
DARWIN_ARM64="matiz_${VERSION}_darwin_arm64.tar.gz"
WIN_AMD64="matiz_${VERSION}_windows_amd64.zip"
WIN_ARM64="matiz_${VERSION}_windows_arm64.zip"

SHA_LINUX_AMD64="$(sha_for "${LINUX_AMD64}")"
SHA_LINUX_ARM64="$(sha_for "${LINUX_ARM64}")"
SHA_DARWIN_AMD64="$(sha_for "${DARWIN_AMD64}")"
SHA_DARWIN_ARM64="$(sha_for "${DARWIN_ARM64}")"
SHA_WIN_AMD64="$(sha_for "${WIN_AMD64}")"
SHA_WIN_ARM64="$(sha_for "${WIN_ARM64}")"

BASE_URL="https://github.com/${REPO}/releases/download/${TAG}"
RELEASE_DATE="$(date -u +%Y-%m-%d)"

# ── Homebrew Formula (matiz.rb) ──────────────────────────────────────────────
cat > "${OUT_DIR}/matiz.rb" <<EOF
class Matiz < Formula
  desc "Paleta tropical baiana circadiana, pensada para cuidar dos nossos olhos"
  homepage "https://matiz.kirimure.io"
  version "${VERSION}"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "${BASE_URL}/${DARWIN_ARM64}"
      sha256 "${SHA_DARWIN_ARM64}"
    else
      url "${BASE_URL}/${DARWIN_AMD64}"
      sha256 "${SHA_DARWIN_AMD64}"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "${BASE_URL}/${LINUX_ARM64}"
      sha256 "${SHA_LINUX_ARM64}"
    else
      url "${BASE_URL}/${LINUX_AMD64}"
      sha256 "${SHA_LINUX_AMD64}"
    end
  end

  def install
    bin.install "matiz"
  end

  test do
    assert_match "${VERSION}", shell_output("#{bin}/matiz version")
  end
end
EOF

# ── Scoop Manifest (matiz.json) ──────────────────────────────────────────────
cat > "${OUT_DIR}/matiz.json" <<EOF
{
  "version": "${VERSION}",
  "description": "Do nascer do sol na areia ao oceano profundo da noite: uma paleta tropical baiana, pensada para cuidar dos nossos olhos.",
  "homepage": "https://matiz.kirimure.io",
  "license": "MIT",
  "architecture": {
    "64bit": {
      "url": "${BASE_URL}/${WIN_AMD64}",
      "hash": "${SHA_WIN_AMD64}"
    },
    "arm64": {
      "url": "${BASE_URL}/${WIN_ARM64}",
      "hash": "${SHA_WIN_ARM64}"
    }
  },
  "bin": "matiz.exe",
  "checkver": {
    "github": "https://github.com/${REPO}"
  },
  "autoupdate": {
    "architecture": {
      "64bit": {
        "url": "https://github.com/${REPO}/releases/download/v\$version/matiz_\$version_windows_amd64.zip"
      },
      "arm64": {
        "url": "https://github.com/${REPO}/releases/download/v\$version/matiz_\$version_windows_arm64.zip"
      }
    }
  }
}
EOF

# ── Winget Manifests ─────────────────────────────────────────────────────────
cat > "${OUT_DIR}/kirimure.Matiz.yaml" <<EOF
PackageIdentifier: kirimure.Matiz
PackageVersion: ${VERSION}
DefaultLocale: pt-BR
ManifestType: version
ManifestVersion: 1.12.0
EOF

cat > "${OUT_DIR}/kirimure.Matiz.locale.pt-BR.yaml" <<EOF
PackageIdentifier: kirimure.Matiz
PackageVersion: ${VERSION}
PackageLocale: pt-BR
Publisher: kirimure.io
PublisherUrl: https://kirimure.io
PackageName: Matiz
PackageUrl: https://matiz.kirimure.io
License: MIT
LicenseUrl: https://github.com/${REPO}/blob/main/LICENSE
ShortDescription: Paleta tropical baiana circadiana, pensada para cuidar dos nossos olhos.
Description: >-
  Do nascer do sol na areia ao oceano profundo da noite: uma paleta tropical baiana
  com equilíbrio Solarized, ajuste solar offline e 4 variantes (Alvorada, Dia, Entardecer e Noite).
Tags:
  - colorscheme
  - paleta
  - solarized
  - oled
  - terminal
  - salvador
ManifestType: defaultLocale
ManifestVersion: 1.12.0
EOF

cat > "${OUT_DIR}/kirimure.Matiz.installer.yaml" <<EOF
PackageIdentifier: kirimure.Matiz
PackageVersion: ${VERSION}
InstallerType: zip
NestedInstallerType: portable
NestedInstallerFiles:
  - RelativeFilePath: matiz.exe
    PortableCommandAlias: matiz
ReleaseDate: ${RELEASE_DATE}
Installers:
  - Architecture: x64
    InstallerUrl: ${BASE_URL}/${WIN_AMD64}
    InstallerSha256: ${SHA_WIN_AMD64}
  - Architecture: arm64
    InstallerUrl: ${BASE_URL}/${WIN_ARM64}
    InstallerSha256: ${SHA_WIN_ARM64}
ManifestType: installer
ManifestVersion: 1.12.0
EOF

# ── Chocolatey Package Sources ───────────────────────────────────────────────
cat > "${OUT_DIR}/chocolatey/matiz.nuspec" <<EOF
<?xml version="1.0" encoding="utf-8"?>
<package xmlns="http://schemas.microsoft.com/packaging/2015/06/nuspec.xsd">
  <metadata>
    <id>matiz</id>
    <version>${VERSION}</version>
    <title>Matiz</title>
    <authors>kirimure.io</authors>
    <owners>kirimure.io</owners>
    <projectUrl>https://matiz.kirimure.io</projectUrl>
    <projectSourceUrl>https://github.com/${REPO}</projectSourceUrl>
    <licenseUrl>https://github.com/${REPO}/blob/main/LICENSE</licenseUrl>
    <requireLicenseAcceptance>false</requireLicenseAcceptance>
    <summary>Paleta tropical baiana circadiana, pensada para cuidar dos nossos olhos.</summary>
    <description>Do nascer do sol na areia ao oceano profundo da noite: família de esquemas de cores costeira e circadiana com equilíbrio Solarized, instalador TUI e ajuste solar offline.</description>
    <tags>matiz colorscheme solarized oled terminal salvador bahia</tags>
  </metadata>
  <files>
    <file src="tools\**" target="tools" />
  </files>
</package>
EOF

cat > "${OUT_DIR}/chocolatey/tools/chocolateyinstall.ps1" <<EOF
\$ErrorActionPreference = 'Stop'

\$packageArgs = @{
  packageName    = 'matiz'
  unzipLocation  = "\$(Split-Path -Parent \$MyInvocation.MyCommand.Definition)"
  url64bit       = '${BASE_URL}/${WIN_AMD64}'
  checksum64     = '${SHA_WIN_AMD64}'
  checksumType64 = 'sha256'
}

Install-ChocolateyZipPackage @packageArgs
EOF

cat > "${OUT_DIR}/chocolatey/tools/VERIFICATION.txt" <<EOF
VERIFICATION
Binários oficiais publicados em: https://github.com/${REPO}/releases/tag/${TAG}
SHA-256 (${WIN_AMD64}): ${SHA_WIN_AMD64}
SHA-256 (${WIN_ARM64}): ${SHA_WIN_ARM64}
EOF

echo "Manifests gerados em ${OUT_DIR}"

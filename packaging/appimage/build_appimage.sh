#!/bin/sh
# Constrói o AppImage do Organizador de Arquivos (Go + Fyne).
#
# Executado dentro do contêiner (docker compose run --rm build-appimage) ou em
# CI. Variáveis: ROOT (raiz do projeto, padrão /app), OUT_DIR (saída, padrão
# /dist), ARCH (padrão amd64), TARGET_UID/TARGET_GID (dono dos artefatos).
set -eu

ROOT=${ROOT:-/app}
OUT=${OUT_DIR:-/dist}
ARCH=${ARCH:-amd64}
APP_NAME="Organizador-de-Arquivos"
APP_ID="io.github.lbtek.organize-files"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

VERSION=$(sed -n 's/^const Version = "\([^"]*\)".*/\1/p' "$ROOT/internal/core/version.go")
export PATH="/usr/local/go/bin:/tmp/gopath/bin:$PATH"

echo "==> Gerando ícone"
cd "$ROOT"
go run ./packaging/icon > "$WORK/icon.png"

echo "==> Instalando o CLI do Fyne"
go install fyne.io/tools/cmd/fyne@latest

echo "==> fyne package (binário + desktop + ícone)"
mkdir -p "$WORK/app"
cd "$WORK/app"
fyne package -os linux -release \
    -name "$APP_NAME" \
    -app-version "$VERSION" \
    -app-id "$APP_ID" \
    -icon "$WORK/icon.png" \
    -source-dir "$ROOT/cmd/organizer-gui"

echo "==> Montando o AppDir"
mkdir -p "$WORK/pkg"
tar -xf "$WORK/app/$APP_NAME.tar.xz" -C "$WORK/pkg"
APPDIR="$WORK/AppDir"
mkdir -p "$APPDIR/usr/bin" \
         "$APPDIR/usr/share/applications" \
         "$APPDIR/usr/share/icons/hicolor/512x512/apps"
BIN=$(find "$WORK/pkg" -type f -name organizer-gui | head -n 1)
DESKTOP=$(find "$WORK/pkg" -name "*.desktop" | head -n 1)
ICON=$(find "$WORK/pkg" -name "*.png" -path "*pixmaps*" | head -n 1)
cp "$BIN" "$APPDIR/usr/bin/organizer-gui"
cp "$DESKTOP" "$APPDIR/usr/share/applications/"
cp "$ICON" "$APPDIR/usr/share/icons/hicolor/512x512/apps/"
cp "$DESKTOP" "$APPDIR/$(basename "$DESKTOP")"
cp "$ICON" "$APPDIR/$(basename "$ICON")"
# o desktop file do fyne não inclui Categories — o appimagetool exige
for f in "$APPDIR/$(basename "$DESKTOP")" "$APPDIR/usr/share/applications/$(basename "$DESKTOP")"; do
    if ! grep -q "^Categories=" "$f"; then
        printf "Categories=Utility;FileTools;\n" >> "$f"
    fi
done

cat > "$APPDIR/AppRun" <<'APPEOF'
#!/bin/sh
HERE="$(cd "$(dirname "$0")" && pwd -P)"
# ambientes mínimos (CI/containers) nem sempre têm XDG_RUNTIME_DIR/cache
if [ -z "${XDG_RUNTIME_DIR:-}" ]; then
    export XDG_RUNTIME_DIR="/tmp/xdg-runtime-$(id -u)"
    mkdir -p "$XDG_RUNTIME_DIR" 2>/dev/null || true
    chmod 700 "$XDG_RUNTIME_DIR" 2>/dev/null || true
fi
mkdir -p "${XDG_CACHE_HOME:-${HOME:-/tmp}/.cache}/fyne" 2>/dev/null || true
exec "$HERE/usr/bin/organizer-gui" "$@"
APPEOF
chmod +x "$APPDIR/AppRun"

echo "==> Baixando appimagetool"
curl -fsSL -o "$WORK/appimagetool" \
    "https://github.com/AppImage/appimagetool/releases/download/continuous/appimagetool-x86_64.AppImage"
chmod +x "$WORK/appimagetool"

echo "==> Empacotando o AppImage"
mkdir -p "$OUT"
ARCH="$ARCH" "$WORK/appimagetool" --appimage-extract-and-run \
    "$APPDIR" "$OUT/$APP_NAME-$VERSION-x86_64.AppImage"

if [ -n "${TARGET_UID:-}" ] && [ -n "${TARGET_GID:-}" ]; then
    chown -R "${TARGET_UID}:${TARGET_GID}" "$OUT"
fi
echo "==> Pronto: $OUT/$APP_NAME-$VERSION-x86_64.AppImage"

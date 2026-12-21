#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
	echo "Usage: $0 <version> (e.g. v2.0.0)" >&2
	exit 1
fi

VERSION="$1"

if ! git diff --quiet || ! git diff --cached --quiet; then
	echo "Error: working tree has uncommitted changes to tracked files." >&2
	exit 1
fi

if git rev-parse -q --verify "refs/tags/${VERSION}" >/dev/null; then
	echo "Error: tag ${VERSION} already exists." >&2
	exit 1
fi

REMOTE_URL="$(git remote get-url origin)"
TMPDIR="$(mktemp -d)"
trap 'rm -rf "$TMPDIR"' EXIT

echo "Building ${VERSION}..."
./build.sh

echo "Packaging desktop archives..."
mkdir -p ./dist/releases

package_tar() {
	local target="$1" binary="$2"
	local pkg="magewars-${VERSION}-${target}"
	mkdir -p "${TMPDIR}/${pkg}"
	cp "./dist/${binary}" "${TMPDIR}/${pkg}/magewars"
	cp "./dist/magewars.data" "${TMPDIR}/${pkg}/magewars.data"
	tar -czf "./dist/releases/${pkg}.tar.gz" -C "${TMPDIR}" "${pkg}"
}

package_zip() {
	local target="$1" binary="$2"
	local pkg="magewars-${VERSION}-${target}"
	mkdir -p "${TMPDIR}/${pkg}"
	cp "./dist/${binary}" "${TMPDIR}/${pkg}/magewars.exe"
	cp "./dist/magewars.data" "${TMPDIR}/${pkg}/magewars.data"
	(cd "${TMPDIR}" && zip -rq "${OLDPWD}/dist/releases/${pkg}.zip" "${pkg}")
}

package_zip "windows-amd64" "magewars-windows-amd64.exe"
package_tar "darwin-arm64" "magewars-darwin-arm64"
package_tar "darwin-amd64" "magewars-darwin-amd64"
package_tar "linux-amd64" "magewars-linux-amd64"

echo "Publishing web build to gh-pages..."
PAGES_DIR="${TMPDIR}/gh-pages"
mkdir -p "${PAGES_DIR}"
cp ./dist/index.html ./dist/wasm_exec.js ./dist/magewars.wasm ./dist/magewars.data "${PAGES_DIR}/"
touch "${PAGES_DIR}/.nojekyll"

(
	cd "${PAGES_DIR}"
	git init -q
	git add .
	git commit -q -m "Release ${VERSION}"
	git push --force "${REMOTE_URL}" HEAD:gh-pages
)

echo "Tagging and pushing ${VERSION}..."
git tag -a "${VERSION}" -m "Release ${VERSION}"
git push origin "${VERSION}"

ARCHIVES=(
	"./dist/releases/magewars-${VERSION}-windows-amd64.zip"
	"./dist/releases/magewars-${VERSION}-darwin-arm64.tar.gz"
	"./dist/releases/magewars-${VERSION}-darwin-amd64.tar.gz"
	"./dist/releases/magewars-${VERSION}-linux-amd64.tar.gz"
)

if command -v gh >/dev/null 2>&1; then
	echo "Creating GitHub Release ${VERSION}..."
	gh release create "${VERSION}" "${ARCHIVES[@]}" --title "${VERSION}" --generate-notes
else
	echo ""
	echo "Done! Web build pushed to gh-pages and tag ${VERSION} pushed."
	echo "gh CLI not found; upload these desktop archives manually:"
	for f in "${ARCHIVES[@]}"; do
		echo "  ${f}"
	done
	echo "at: https://github.com/griffithsh/magewars/releases/new?tag=${VERSION}"
fi

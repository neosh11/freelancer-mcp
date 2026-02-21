#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT_DIR"

VERSION="${VERSION:-}"
ARTIFACTS_DIR="${ARTIFACTS_DIR:-$ROOT_DIR/dist/release}"
TAP_DIR="${TAP_DIR:-}"
GITHUB_OWNER="${GITHUB_OWNER:-neosh11}"
GITHUB_REPO="${GITHUB_REPO:-freelancer-mcp}"
FORMULA_REL_PATH="${FORMULA_REL_PATH:-Formula/mcp/freelancer-mcp.rb}"

if [[ -z "${VERSION}" ]]; then
  echo "VERSION is required (example: 0.2.0)" >&2
  exit 1
fi
if [[ -z "${TAP_DIR}" ]]; then
  echo "TAP_DIR is required" >&2
  exit 1
fi
if [[ ! -d "${ARTIFACTS_DIR}" ]]; then
  echo "ARTIFACTS_DIR not found: ${ARTIFACTS_DIR}" >&2
  exit 1
fi
if [[ ! -d "${TAP_DIR}" ]]; then
  echo "TAP_DIR not found: ${TAP_DIR}" >&2
  exit 1
fi

ARM_ARTIFACT="freelancer-mcp-v${VERSION}-macos-arm64.tar.gz"
X64_ARTIFACT="freelancer-mcp-v${VERSION}-macos-x86_64.tar.gz"
ARM_SHA_FILE="${ARTIFACTS_DIR}/${ARM_ARTIFACT}.sha256"
X64_SHA_FILE="${ARTIFACTS_DIR}/${X64_ARTIFACT}.sha256"

if [[ ! -f "${ARM_SHA_FILE}" ]]; then
  echo "Missing SHA file: ${ARM_SHA_FILE}" >&2
  exit 1
fi
if [[ ! -f "${X64_SHA_FILE}" ]]; then
  echo "Missing SHA file: ${X64_SHA_FILE}" >&2
  exit 1
fi

extract_sha() {
  local sha_file="$1"
  awk '{print $1}' "${sha_file}" | tr -d '[:space:]'
}

ARM_SHA="$(extract_sha "${ARM_SHA_FILE}")"
X64_SHA="$(extract_sha "${X64_SHA_FILE}")"

if [[ -z "${ARM_SHA}" || -z "${X64_SHA}" ]]; then
  echo "Failed to extract SHA values from artifact files" >&2
  exit 1
fi

FORMULA_PATH="${TAP_DIR}/${FORMULA_REL_PATH}"
mkdir -p "$(dirname "${FORMULA_PATH}")"

cat > "${FORMULA_PATH}" <<FORMULA
class FreelancerMcp < Formula
  desc "MCP server for Freelancer.com client and marketplace automation"
  homepage "https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}"
  version "${VERSION}"
  license "MIT"
  depends_on :macos

  if Hardware::CPU.arm?
    url "https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}/releases/download/v${VERSION}/${ARM_ARTIFACT}"
    sha256 "${ARM_SHA}"
  else
    url "https://github.com/${GITHUB_OWNER}/${GITHUB_REPO}/releases/download/v${VERSION}/${X64_ARTIFACT}"
    sha256 "${X64_SHA}"
  end

  def install
    if (buildpath/"freelancer-mcp").directory?
      bin.install "freelancer-mcp/freelancer-mcp"
    else
      bin.install "freelancer-mcp"
    end
  end

  test do
    output = shell_output("#{bin}/freelancer-mcp --version")
    assert_match "${VERSION}", output
  end
end
FORMULA

echo "Updated formula at ${FORMULA_PATH}" 

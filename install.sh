#!/usr/bin/env bash
set -euo pipefail

REPO="lznauy/interviewer"
SKILL_DIR="${SKILL_DIR:-$HOME/.claude/skills/interview}"
GITHUB="https://github.com/${REPO}"

echo "🥷 Interview Skill Installer"
echo ""

# Detect OS and arch
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "❌ 不支持的架构: $ARCH"
    exit 1
    ;;
esac

case "$OS" in
  linux|darwin) ;;
  *)
    echo "❌ 不支持的操作系统: $OS"
    exit 1
    ;;
esac

BINARY="interviewer-${OS}-${ARCH}"

# 1. Create skill directory structure
echo "▸ 创建目录结构..."
mkdir -p "$SKILL_DIR/scripts"
echo "  ✓ $SKILL_DIR/"

# 2. Download CLI binary
echo "▸ 下载 interviewer CLI (${OS}/${ARCH})..."

# Try latest release first, fall back to building from source
DOWNLOAD_URL=""
LATEST_TAG=""

# Check if there's a latest release
if command -v curl &>/dev/null; then
  LATEST_TAG=$(curl -fsSL -o /dev/null -w '%{url_effective}' "${GITHUB}/releases/latest" 2>/dev/null | grep -oP 'v[\d.]+$' || true)
elif command -v wget &>/dev/null; then
  LATEST_TAG=$(wget -qO /dev/null --spider "${GITHUB}/releases/latest" 2>&1 | grep -oP 'v[\d.]+$' || true)
fi

if [ -n "$LATEST_TAG" ]; then
  DOWNLOAD_URL="${GITHUB}/releases/download/${LATEST_TAG}/${BINARY}"
fi

if [ -n "$DOWNLOAD_URL" ]; then
  echo "  版本: ${LATEST_TAG}"
  if command -v curl &>/dev/null; then
    curl -fsSL -o "$SKILL_DIR/scripts/interviewer" "$DOWNLOAD_URL"
  elif command -v wget &>/dev/null; then
    wget -qO "$SKILL_DIR/scripts/interviewer" "$DOWNLOAD_URL"
  fi
  chmod +x "$SKILL_DIR/scripts/interviewer"
  echo "  ✓ $SKILL_DIR/scripts/interviewer"
else
  # Fallback: build from source if Go is available
  echo "  ⚠ 未找到预编译二进制，尝试从源码编译..."
  if ! command -v go &>/dev/null; then
    echo "  ❌ 需要 Go 环境，请先安装 Go: https://go.dev/dl/"
    exit 1
  fi
  REPO_DIR="$(cd "$(dirname "$0")" && pwd)"
  cd "$REPO_DIR"
  go build -o "$SKILL_DIR/scripts/interviewer" ./cmd/interviewer/
  echo "  ✓ $SKILL_DIR/scripts/interviewer (从源码编译)"
fi

# 3. Install SKILL.md
echo "▸ 安装 SKILL.md..."
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
if [ -f "$SCRIPT_DIR/SKILL.md" ]; then
  cp "$SCRIPT_DIR/SKILL.md" "$SKILL_DIR/SKILL.md"
else
  echo "  ⚠ 本地未找到 SKILL.md，从远程下载..."
  if command -v curl &>/dev/null; then
    curl -fsSL -o "$SKILL_DIR/SKILL.md" "${GITHUB}/raw/main/SKILL.md"
  elif command -v wget &>/dev/null; then
    wget -qO "$SKILL_DIR/SKILL.md" "${GITHUB}/raw/main/SKILL.md"
  fi
fi
echo "  ✓ $SKILL_DIR/SKILL.md"

echo ""
echo "✅ 安装完成！在 Claude Code 中说「帮我准备面试」即可开始。"

# Homebrew Release Notes (good-mcps Tap)

Target tap repository:
- `/Users/neoshsheikh/Documents/github/homebrew-good-mcps`

## Goal

Distribute `freelancer-mcp` via Homebrew tap `good-mcps` with repeatable release mechanics.

## Packaging contract

1. Build release artifacts from `freelancer-mcp` repository tags.
2. Publish assets (at minimum):
   - `freelancer-mcp_darwin_arm64.tar.gz`
   - `freelancer-mcp_darwin_amd64.tar.gz`
   - `freelancer-mcp_linux_arm64.tar.gz`
   - `freelancer-mcp_linux_amd64.tar.gz`
   - `checksums.txt`
3. Formula in tap points to GitHub release URLs + sha256.

## Formula naming

- Formula file: `Formula/freelancer-mcp.rb`
- Install binary name: `freelancer-mcp`

## Suggested formula skeleton

```ruby
class FreelancerMcp < Formula
  desc "MCP server for Freelancer.com automation"
  homepage "https://github.com/neosh11/freelancer-mcp"
  url "https://github.com/neosh11/freelancer-mcp/releases/download/v0.1.0/freelancer-mcp_darwin_arm64.tar.gz"
  sha256 "REPLACE_WITH_REAL_SHA256"
  license "MIT"

  def install
    bin.install "freelancer-mcp"
  end

  test do
    assert_match "freelancer-mcp", shell_output("#{bin}/freelancer-mcp --version")
  end
end
```

## Release workflow

1. Tag in `freelancer-mcp` repo (e.g. `v0.2.0`).
2. Build + upload release assets.
3. Update tap formula URL+sha in `homebrew-good-mcps`.
4. Test install locally:
   - `brew tap good-mcps /Users/neoshsheikh/Documents/github/homebrew-good-mcps`
   - `brew install freelancer-mcp`
   - `freelancer-mcp --version`

## Cross-platform note

Homebrew covers macOS and Linux users. Windows distribution should continue through release binaries (`.zip` + `.exe`) and Codex MCP path registration.

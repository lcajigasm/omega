# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.51.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.51.0/omega_0.51.0_darwin_arm64.tar.gz"
      sha256 "1dc24ef4882f7f428835e394f057436228d97a3e3c5cdb0499eeae85fe79bb55"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.51.0/omega_0.51.0_darwin_amd64.tar.gz"
      sha256 "7373e948ab3734a250f358b9fa367d8316fb8446c83aef63cb073a09e63891e9"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.51.0/omega_0.51.0_linux_arm64.tar.gz"
      sha256 "1ed0862766e910e3076206d1c5daf32f7c8a823bd28c85c7c4a4357ed46a8340"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.51.0/omega_0.51.0_linux_amd64.tar.gz"
      sha256 "13b505afa62cbd86f2dcaa186e7bf4b96c6792847bf515f9d0f6ddbff288a4ed"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.51.0_windows_amd64.zip sha256 5cb1a1b7cb333f1619d8cad9c4c1b9c0dcda131be8193d10b9a680351a473ede
  # omega_0.51.0_windows_arm64.zip sha256 cc1388e36ea5ba0efaa31093e436f1ac488a97cbcf255edc5864c1cbf563cb08

  def install
    bin.install "omega"
    generate_completions_from_executable(bin/"omega", "completion", shell_parameter_format: :cobra)
  end

  def caveats
    <<~EOS
      Configure a provider and API key with:
        omega setup
      Optional backends (macOS / Linux):
        brew install topgrade mole
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/omega --version")
    assert_match "brew", shell_output("#{bin}/omega steps")
  end
end

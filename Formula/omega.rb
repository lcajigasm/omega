# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.54.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.54.0/omega_0.54.0_darwin_arm64.tar.gz"
      sha256 "86aebb135961a16f26d8548d6b947fd888750463b96eb317aa916bff03b26103"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.54.0/omega_0.54.0_darwin_amd64.tar.gz"
      sha256 "c3076336062fa59c596e15ad64c8cf1b2119c9b7a541d94666b108bc0977ce64"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.54.0/omega_0.54.0_linux_arm64.tar.gz"
      sha256 "1df0e1e742a03baf8484b887354001b1784d65cdb48c2be02fb652f0040b47dd"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.54.0/omega_0.54.0_linux_amd64.tar.gz"
      sha256 "90269d5c50adcb02cce0f604151a8158e20b2fed8e40915c7911781919d824d0"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.54.0_windows_amd64.zip sha256 4ef4d1e956a6f08cde93a033283465aa12e394442b7ddd9065ed11099eaba012
  # omega_0.54.0_windows_arm64.zip sha256 fde0253c368255e1d8cdba5ca0d845bded53276b22b931c1102ef816478f3264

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

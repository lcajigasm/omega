# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.40.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.40.0/omega_0.40.0_darwin_arm64.tar.gz"
      sha256 "a69a925907e7570dad5ec1fec92886514e446dd503ba87ede73792600b80f644"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.40.0/omega_0.40.0_darwin_amd64.tar.gz"
      sha256 "d01536c2464a1b182b8fccc69d1a9f67d9ab43e9ebf765b42be5241f60cb8002"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.40.0/omega_0.40.0_linux_arm64.tar.gz"
      sha256 "326d4b7c6257873fa662daf60902f0332cc20b3000483ef503a5d3bb1e70b66b"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.40.0/omega_0.40.0_linux_amd64.tar.gz"
      sha256 "7e3832685cbdc4edb6f924725ef180caba22cb754f7c69d6453e34db0a2659e6"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.40.0_windows_amd64.zip sha256 687dc46b7a46d659a3229caed5fc47cee741a08dab4404284ce9057ff6f61de8
  # omega_0.40.0_windows_arm64.zip sha256 a735971c25521ed723fd9f97e444b8e083dbdaafbea0904fd6f465ec4a72ea9e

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

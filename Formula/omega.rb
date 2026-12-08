# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.42.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.42.0/omega_0.42.0_darwin_arm64.tar.gz"
      sha256 "0362694c7fd4efc55c63e57f9a8ad3db08e8bed5e8631e275b88f5f4eb7be18e"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.42.0/omega_0.42.0_darwin_amd64.tar.gz"
      sha256 "2180bb679250376286f585151d2fc3e6d89df5a16bf6d526acab3c2e788f061f"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.42.0/omega_0.42.0_linux_arm64.tar.gz"
      sha256 "ef124d32220b74ac7b90eea1fd4cce9df1b75eb484ea96c5eea5a10f8a7e66fa"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.42.0/omega_0.42.0_linux_amd64.tar.gz"
      sha256 "c0d1762860dbfec5a823155c52cdcd0dc00b1ceb255f579fb66d8a44055a08b1"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.42.0_windows_amd64.zip sha256 c5d02a57ce33d58b4401466033da4b4c3ab0b953a69a1c72d75a3685f1a493d6
  # omega_0.42.0_windows_arm64.zip sha256 15d858efbe75f572158b3652076c51a92cac822c45e9f5eb849cacf3ee064c52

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

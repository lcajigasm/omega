# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.45.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.45.0/omega_0.45.0_darwin_arm64.tar.gz"
      sha256 "2ef83abb96f39e28cc9b7684de1dba20deee03045e1d23a621ceb7f208df59e6"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.45.0/omega_0.45.0_darwin_amd64.tar.gz"
      sha256 "afd78f52632a903ec6e881998fdeb5b9a6476334deaf2e67c270a5869d01a730"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.45.0/omega_0.45.0_linux_arm64.tar.gz"
      sha256 "38a9ffdc8713bbe3914d13a589b3145da94f5770d29297da8d976efae6abfce9"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.45.0/omega_0.45.0_linux_amd64.tar.gz"
      sha256 "1e64ddafc4582d392dbddce8c07d0f6d611c4568a9c3299a31cbafe22607fec5"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.45.0_windows_amd64.zip sha256 6ce0f2121273f8ccac551cd10e0021963806a5556f6f6f788dc684feac40f4c3
  # omega_0.45.0_windows_arm64.zip sha256 66d6fc82177ec99e20e72651e2e62457c34bc4792edfc1ce8ceef26b4eff9a3e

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

# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.47.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.0/omega_0.47.0_darwin_arm64.tar.gz"
      sha256 "6c871c8e1ddcc6803c1332ff10a5f221797f8cfefc9148d93414fb91217d801b"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.0/omega_0.47.0_darwin_amd64.tar.gz"
      sha256 "37dda656d8d3615832504ecf79052a1cc9d925e16720a7e60fd0838a62382fdf"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.0/omega_0.47.0_linux_arm64.tar.gz"
      sha256 "33b1f38187210f1e46b5f1780ae43aa65c5f7b7b7dfc03c456ffc071b903f83f"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.0/omega_0.47.0_linux_amd64.tar.gz"
      sha256 "a26a8fe88d0dc9cfa35cacce3403f2b7327ee3a95907fadd2f7ff25bff7774f0"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.47.0_windows_amd64.zip sha256 e24debe8fec0801c51a5b4ddf0f06acaf55529d3f6b305246bb9db51e8060dc7
  # omega_0.47.0_windows_arm64.zip sha256 2f4b04685917fea6a2b0b6fa6ed691be1d545f30beadc9c16a03ee3313ac2666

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

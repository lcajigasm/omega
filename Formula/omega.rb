# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.52.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.52.0/omega_0.52.0_darwin_arm64.tar.gz"
      sha256 "3edd09f8bb2c83b28bbc7a2940ef233b9d8038873bfa83cb0a2ba1feaac9ea38"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.52.0/omega_0.52.0_darwin_amd64.tar.gz"
      sha256 "5b92b66b57a9f39b776b024a481eabec2f128bd8e2baff507aeac6c9adc65b77"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.52.0/omega_0.52.0_linux_arm64.tar.gz"
      sha256 "cdc25f47181b92f4b490c6981591e7bb3a2e60025344e3fafe1042d58c2b77da"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.52.0/omega_0.52.0_linux_amd64.tar.gz"
      sha256 "0669c6f381025d67cbe50b4adbc7e346360344baa37903e2fd1501330e11f8be"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.52.0_windows_amd64.zip sha256 ab26566e3ca4e0e073d9a91fcbedafd59528c31720daf789cbbdf246c2ed8bce
  # omega_0.52.0_windows_arm64.zip sha256 e94c0d087a2c343191645c45ce3c15a082329c5a5ad7f15bc2226724cd3daa4c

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

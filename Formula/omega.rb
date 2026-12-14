# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.48.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.48.0/omega_0.48.0_darwin_arm64.tar.gz"
      sha256 "67abb492b72667a816c36852f30c7e7370560385a15f92c678e07004f1b62bb6"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.48.0/omega_0.48.0_darwin_amd64.tar.gz"
      sha256 "533918bac9a29f4bc645473af6b9e5d336ca18894d15a199022f5ae65ba9cc45"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.48.0/omega_0.48.0_linux_arm64.tar.gz"
      sha256 "4cecc196f5415fb373158ff185a7435ad14840acebf02626e1cda17681ef4a68"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.48.0/omega_0.48.0_linux_amd64.tar.gz"
      sha256 "68b5b545b8c820514b0bfbc5d291a5cbd67511fe7762da668961fc1741f6290e"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.48.0_windows_amd64.zip sha256 29954a93f2af914424015f57488e8e88373cbee0b1aa077b1e5165f221f5bbba
  # omega_0.48.0_windows_arm64.zip sha256 5ec5f252a4dbe0d55d0ac905f9bd2ed6f77432eadd1e96af500d7c4af4b43b58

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

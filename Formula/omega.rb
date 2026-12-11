# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.46.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.0/omega_0.46.0_darwin_arm64.tar.gz"
      sha256 "60618b1591c119350bf3bdd40c679ad6d92b48a4c807179aec542bbfaa4f8bd3"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.0/omega_0.46.0_darwin_amd64.tar.gz"
      sha256 "d060d44a895ff7e12f3b5e1264297732806d0a5453b0b3ea5985dbe4212ef17a"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.0/omega_0.46.0_linux_arm64.tar.gz"
      sha256 "78d6c40585640ce1fc7a9332ceb4b1569bbaa50e918b65891f1532eb60dafaa3"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.0/omega_0.46.0_linux_amd64.tar.gz"
      sha256 "29d22399b729e22834d59d18d2771c1d5c25058601086e03c2c4ef95f7084849"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.46.0_windows_amd64.zip sha256 60dd901c26d2ed04d4913e7decb9811ef75eda810834a79c6d71454bbed2e052
  # omega_0.46.0_windows_arm64.zip sha256 64fc7024791c698be4125cba58d5695934da7f767b12f161c36cc2d41e632b32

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

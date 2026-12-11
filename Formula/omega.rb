# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.46.1"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.1/omega_0.46.1_darwin_arm64.tar.gz"
      sha256 "c720318fb3a04f1698e9a334de8e0f0e63301e855325479b7b233bd0476821fb"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.1/omega_0.46.1_darwin_amd64.tar.gz"
      sha256 "eb50435f96733156a13301c77dbb81bc74501139c8c0e1baf66fac4f9b65d401"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.1/omega_0.46.1_linux_arm64.tar.gz"
      sha256 "d15a8f8bbf55bd4a50157d6ef454e80e9fd13d000dfecdf084867d022ac32ae4"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.46.1/omega_0.46.1_linux_amd64.tar.gz"
      sha256 "b4fcc53ed9a4040b2e590e400dbf61a690789996582fde3693e411ee365d4532"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.46.1_windows_amd64.zip sha256 d5e72ffc3845b19803a6947d689aa445c79ce66f1f3028f4cec08d9f3050995d
  # omega_0.46.1_windows_arm64.zip sha256 8e634215173e0fe5db7b6b50f8b4f62775b7d071bf2f7014477c2be76460f040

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

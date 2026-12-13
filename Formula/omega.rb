# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.47.2"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.2/omega_0.47.2_darwin_arm64.tar.gz"
      sha256 "ae7bc9ee8faad5bbf22a8e4497106b10c15fa5f38507a75a01913913d8361dbd"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.2/omega_0.47.2_darwin_amd64.tar.gz"
      sha256 "69441d75325a39b60ebc9627db58378491ef82c6cd6384e4399f28c90739bd1c"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.2/omega_0.47.2_linux_arm64.tar.gz"
      sha256 "cd4aa61c9731497c5b6739994ee6bdbae44ed6ca5a1f8d27c3783579466b1122"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.2/omega_0.47.2_linux_amd64.tar.gz"
      sha256 "6d17c40bfacbb172330d9ce2ee03bee78fc67056071581e8cff910a022dade8a"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.47.2_windows_amd64.zip sha256 fb28e98657994c3ab373d312e2e181126511f34848b820e52a2085927e006164
  # omega_0.47.2_windows_arm64.zip sha256 b164af0753cbb1d40ab686dc8ab46857d9b5be6e619a6b7a173fbe58c50e64c5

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

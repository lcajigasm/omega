# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven macOS maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.38.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.38.0/omega_0.38.0_darwin_arm64.tar.gz"
      sha256 "59344f1c9365ad8143996a9ddeb75887385352ebe565b6f49c652808ec7367fa"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.38.0/omega_0.38.0_darwin_amd64.tar.gz"
      sha256 "f730878e70abd926a04d50ba9ca879a7fbb18f52e360d2eaffd3b2bf705dc886"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.38.0/omega_0.38.0_linux_arm64.tar.gz"
      sha256 "3bf06527dbf6e46f51c082c7912b7395b00f1942c3742bb9689fbf53e543b51e"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.38.0/omega_0.38.0_linux_amd64.tar.gz"
      sha256 "be50141f62ecaa8faee76cd5574dde1ea96359175d24a541ed54fccdb3103005"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.38.0_windows_amd64.zip sha256 76979b89e1edb0e1fd842a31b67262e6abab4a6a964d19bf0a5cfa1bce52a29a
  # omega_0.38.0_windows_arm64.zip sha256 31d97ed70d7e0a56c277e6b23343e70ba5563a84b279f031c81dc3d4d0471512

  def install
    bin.install "omega"
    generate_completions_from_executable(bin/"omega", "completion", shell_parameter_format: :cobra)
  end

  def caveats
    <<~EOS
      Configure a provider and API key with:
        omega setup
      Maintenance steps target macOS. topgrade and Mole are optional backends:
        brew install topgrade mole
    EOS
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/omega --version")
    assert_match "brew", shell_output("#{bin}/omega steps")
  end
end

# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.49.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.49.0/omega_0.49.0_darwin_arm64.tar.gz"
      sha256 "fe7f6d5b160237e2986f652e067ee6955600a3b6f8cc85ee644bb1df31ead461"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.49.0/omega_0.49.0_darwin_amd64.tar.gz"
      sha256 "3dea1ef99779aed152c8033fbfc323e78ddb17646d82e85cd56ab9afe3e945fa"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.49.0/omega_0.49.0_linux_arm64.tar.gz"
      sha256 "97bb81dbbc411bf7ba9a79a5de8d1ce7b158393c0fb0e404c10b3dc0ee89e898"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.49.0/omega_0.49.0_linux_amd64.tar.gz"
      sha256 "b03566db8d43eb37bac5993fa4cbfe78a9a54115a10668a44f4c97a28852e45d"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.49.0_windows_amd64.zip sha256 84cf60bfac4470008eb06dd6a5938d4639cf3e3fe0507d7abdbab22d328f76ac
  # omega_0.49.0_windows_arm64.zip sha256 c262b1582831d613d44380357cbbb5f87606d59dbe1a70a7f7f8c283b468c604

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

# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.41.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.41.0/omega_0.41.0_darwin_arm64.tar.gz"
      sha256 "0bff10634f63eb9ed22c888cb8f68e78d5d97e8ddc8e32d9a52f1d39f3ffefe4"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.41.0/omega_0.41.0_darwin_amd64.tar.gz"
      sha256 "140ad8f11b721fc9f14cc8bf149cecbb5541194de69694b2ab01458964d73187"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.41.0/omega_0.41.0_linux_arm64.tar.gz"
      sha256 "f8108f99b5ca80f2dfeaeebd9e7ef5131fb66eed19c223af253360ec40cc73e4"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.41.0/omega_0.41.0_linux_amd64.tar.gz"
      sha256 "f09875d4a3c4be15224a8d656e5bddcf3cd722ade0a068863c0ca9c4e5e37f7b"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.41.0_windows_amd64.zip sha256 aaa7bab5622f1fb7ecd762791d451c9ead704f1277912edb61e8ada01658830d
  # omega_0.41.0_windows_arm64.zip sha256 446e93e436f283b6b5a215927a9ec8c54bd9eed659174292fff737c0cac93221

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

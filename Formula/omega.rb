# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.47.4"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.4/omega_0.47.4_darwin_arm64.tar.gz"
      sha256 "6c0cee78eb15a9be1076ebe5522fbc88a5895f499fd8fb7f996c7334373aa0fc"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.4/omega_0.47.4_darwin_amd64.tar.gz"
      sha256 "bbfa1101e3032f9cd36fcb89acb41a672bc88d908bde8cef7649c46cc6281452"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.4/omega_0.47.4_linux_arm64.tar.gz"
      sha256 "41d892a1dc5e27be667fb49b1952cf33ef494a537e32a56962598201b8f713a5"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.4/omega_0.47.4_linux_amd64.tar.gz"
      sha256 "7bec094123ac1f3b427627d5546f8f920bd203c55c43261c82e0ab03f003bf3b"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.47.4_windows_amd64.zip sha256 92fc17880a3c781e15ff23f383a71e510b546415fc6fb5fca862a3d720b821aa
  # omega_0.47.4_windows_arm64.zip sha256 90e3d8ab11c7d710a59979a71091ee4fa84f14213ebbb2cb0634ed04db6fd2d0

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

# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.44.0"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.44.0/omega_0.44.0_darwin_arm64.tar.gz"
      sha256 "c439638669640e9ede532da9a9682cf2f5f583a858e76bd1689bffac6343a6d7"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.44.0/omega_0.44.0_darwin_amd64.tar.gz"
      sha256 "1aa44d3e9fd3a6f347b246d3af581e873611dcbf0d317c0d073e4c89b52a4878"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.44.0/omega_0.44.0_linux_arm64.tar.gz"
      sha256 "acdc31d94960da225656bda351f67a3ff7207cf55cffa60489e7a6be64b5d02c"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.44.0/omega_0.44.0_linux_amd64.tar.gz"
      sha256 "fa41ab6a16d1c07bc181846f6668eff20439e3835247447fd2992a99329ac266"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.44.0_windows_amd64.zip sha256 4c0e9e5f1ad0b465b99979339a6492b616b081cb1a1a16309181912a1bd5e1df
  # omega_0.44.0_windows_arm64.zip sha256 3510ada1bd4393edcfd5d478d166612c8df78c101ee1bb623427c76d0d805211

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

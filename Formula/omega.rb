# Template, not an install path. brew install uses lcajigasm/homebrew-tap,
# which writes its own formula from each release. The release workflow
# rewrites version, urls and sha256 here when a version is published, and
# verify-taps checks the tap copy against the tag.
class Omega < Formula
  desc "AI-driven system maintenance: updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"
  license "MIT"
  version "0.47.3"

  on_macos do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.3/omega_0.47.3_darwin_arm64.tar.gz"
      sha256 "6d30b4e4c77fe374fac999d92cd1451fae36498772e4e41aaaf35e747d48d0bf"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.3/omega_0.47.3_darwin_amd64.tar.gz"
      sha256 "f84c83b617816f09356fdf180274c42297bf27231e3652e2e12e01a7ac7f48b5"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.3/omega_0.47.3_linux_arm64.tar.gz"
      sha256 "a761b1d9051f736ad663c97c1e36f5d811d53d6424d3ffe74b1b38c051e64950"
    end
    on_intel do
      url "https://github.com/lcajigasm/omega/releases/download/v0.47.3/omega_0.47.3_linux_amd64.tar.gz"
      sha256 "62a23987dc9a811ece82563c239566ff2a42346224e36ff12e4646b033e3af13"
    end
  end

  # Windows archives are not installed by Homebrew. The release workflow
  # rewrites these checksums together with the urls above.
  # omega_0.47.3_windows_amd64.zip sha256 19b11b8f62238085caa4641416db5a543d0970dc0bb489b06d950951f365cafd
  # omega_0.47.3_windows_arm64.zip sha256 616e4decebed013ada2adf130125e23ec99ae6e804a042a852526fa4c908a896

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

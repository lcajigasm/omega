# The native macOS desktop app (SwiftUI). brew install uses
# lcajigasm/homebrew-tap, which writes its own copy from each release. The
# release workflow records the version and the sha256 here too, so this file
# shows what was published. Linux and Windows use the classic Wails archives
# (omega-gui_*), not this cask.
cask "omega-app" do
  version "0.45.0"
  sha256 "d11d3ac003e4e4134a4b5a738820cec2c8ff89dcfec1988bd22aa73e5a54a448"

  url "https://github.com/lcajigasm/omega/releases/download/v#{version}/omega-macos-universal.dmg"
  name "omega"
  desc "AI-driven maintenance (native macOS app): updates like topgrade, cleans like Mole"
  homepage "https://github.com/lcajigasm/omega"

  livecheck do
    url :url
    strategy :github_releases do |json, regex|
      json.map do |release|
        next if release["draft"] || release["prerelease"]

        assets = release.fetch("assets", []).map { |asset| asset["name"] }
        next unless assets.include?("omega-macos-universal.dmg")

        match = release["tag_name"]&.match(regex)
        next unless match

        match[1]
      end
    end
  end

  depends_on macos: :ventura

  app "Omega.app"

  # No zap: ~/.config/omega and ~/.local/state/omega belong to the omega
  # command too (brew install lcajigasm/tap/omega), which shares them.

  caveats <<~EOS
    Omega.app is the native SwiftUI desktop app (signed with Developer ID and
    notarized by Apple). On Linux and Windows, use the classic omega-gui
    archives from the same GitHub release.

    The app and the omega command share their configuration and API keys.
    The command is a separate formula:

      brew install lcajigasm/tap/omega
  EOS
end

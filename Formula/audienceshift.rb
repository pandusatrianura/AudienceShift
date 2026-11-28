class Audienceshift < Formula
  desc "Self-Hosted Webhook Studio & Ingress Reverse Tunnel with 0 External Dependencies"
  homepage "https://github.com/pandusatrianura/AudienceShift"
  version "2.1.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/pandusatrianura/AudienceShift/releases/download/v#{version}/audienceshift-darwin-arm64"
      sha256 :no_check
    else
      url "https://github.com/pandusatrianura/AudienceShift/releases/download/v#{version}/audienceshift-darwin-amd64"
      sha256 :no_check
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/pandusatrianura/AudienceShift/releases/download/v#{version}/audienceshift-linux-arm64"
      sha256 :no_check
    else
      url "https://github.com/pandusatrianura/AudienceShift/releases/download/v#{version}/audienceshift-linux-amd64"
      sha256 :no_check
    end
  end

  def install
    binary_name = OS.mac? ? (Hardware::CPU.arm? ? "audienceshift-darwin-arm64" : "audienceshift-darwin-amd64") : (Hardware::CPU.arm? ? "audienceshift-linux-arm64" : "audienceshift-linux-amd64")
    bin.install binary_name => "audienceshift"

    # Generate shell completions
    generate_completions_from_executable(bin/"audienceshift", "completion")
  end

  test do
    assert_match "AudienceShift", shell_output("#{bin}/audienceshift version")
  end
end

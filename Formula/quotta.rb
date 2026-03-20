class Quotta < Formula
  desc "CLI for checking quota usage across providers"
  homepage "https://github.com/NaNomicon/quotta"
  url "https://github.com/NaNomicon/quotta/archive/refs/tags/__QUOTTA_VERSION__.tar.gz"
  sha256 "__QUOTTA_SHA256__"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(output: bin/"quotta"), "./src/cmd/quotta"
  end

  test do
    output = shell_output("#{bin}/quotta -h", 1)
    assert_match "enter watch mode", output
  end
end

class Franzgit < Formula
  desc "A comprehensive Git repository management tool"
  homepage "https://github.com/alpamayo-solutions/franzgit"
  url "https://github.com/alpamayo-solutions/franzgit/archive/v1.0.0.tar.gz"
  sha256 "PLACEHOLDER_SHA256"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", "-o", "franzgit", "."
    bin.install "franzgit"
  end

  test do
    system "#{bin}/franzgit", "--help"
  end
end

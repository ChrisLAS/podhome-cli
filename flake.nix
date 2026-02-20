{
  description = "PodHome CLI - Manage your podcast episodes, clips, and webhooks";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = import nixpkgs { inherit system; };
      in
      {
        packages.podhome-cli = pkgs.buildGoModule {
          pname = "podhome-cli";
          version = "0.1.0";
          src = ./.;
          vendorHash = "sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=";
          CGO_ENABLED = 0;
          ldflags = [
            "-s"
            "-w"
            "-X=github.com/ChrisLAS/podhome-cli/cmd.Version=${self.revision or "dev"}"
          ];
        };

        defaultPackage = self.packages.${system}.podhome-cli;

        apps.podhome-cli = flake-utils.lib.mkApp {
          drv = self.packages.${system}.podhome-cli;
        };

        defaultApp = self.apps.${system}.podhome-cli;

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
          ];
        };
      }
    );
}

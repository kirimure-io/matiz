{
  description = "Matiz — paleta tropical baiana circadiana em binário único Go (zero dependências)";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
    in {
      packages = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in {
          default = pkgs.buildGoModule {
            pname = "matiz";
            version = self.shortRev or "dev";
            src = ./.;
            subPackages = [ "cmd/matiz" ];
            vendorHash = null;
            ldflags = [
              "-s"
              "-w"
              "-X main.version=${self.shortRev or "dev"}"
            ];

            nativeBuildInputs = [ pkgs.installShellFiles pkgs.gzip ];

            postInstall = ''
              installShellCompletion --cmd matiz \
                --bash <($out/bin/matiz completion bash) \
                --zsh  <($out/bin/matiz completion zsh) \
                --fish <($out/bin/matiz completion fish)
              $out/bin/matiz man > matiz.1
              installManPage matiz.1
            '';

            meta = with pkgs.lib; {
              description = "Paleta tropical baiana circadiana, auditoria WCAG/OKLCH/OLED e ajuste solar offline";
              homepage = "https://matiz.kirimure.io";
              license = licenses.mit;
              mainProgram = "matiz";
            };
          };
        });

      apps = forAllSystems (system: {
        default = {
          type = "app";
          program = "${self.packages.${system}.default}/bin/matiz";
        };
      });
    };
}

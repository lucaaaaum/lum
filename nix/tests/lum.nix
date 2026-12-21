self:
{ pkgs, ... }:

pkgs.testers.runNixOSTest {
  name = "lum";

  nodes.machine =
    { pkgs, ... }:
    {
      imports = [ self.nixosModules.lum ];
      environment.systemPackages = [ pkgs.curl ];
      services.lum = {
        enable = true;
        jwtSecretFile = pkgs.writeText "jwt-secret" "a secret only a test may keep in the Nix store";
        settings = {
          instance.name = "Biblioteca de Alexandria";
          metadata.sources = [ ];
        };
      };
    };

  testScript = ''
    machine.wait_for_unit("lum.service")
    machine.wait_for_open_port(8080)
    machine.succeed("curl --fail --silent localhost:8080/api/v1/server | grep 'Biblioteca de Alexandria'")
    machine.succeed("test -f /var/lib/lum/lum.db")
    machine.succeed("test -d /var/lib/lum/data")
    machine.succeed("curl --fail --silent localhost:8080/ | grep -i '<html'")

    machine.systemctl("restart lum.service")
    machine.wait_for_open_port(8080)
    machine.succeed("curl --fail --silent localhost:8080/api/v1/server | grep 'Biblioteca de Alexandria'")
  '';
}

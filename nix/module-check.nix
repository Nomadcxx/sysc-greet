# Evaluates the NixOS module's themes option, which `nix build .#default`
# never reaches. Run from the repository root:
#
#   nix eval --impure --expr 'import ./nix/module-check.nix { }'
#
# It prints true, or fails naming the cases that broke.
{ flake ? builtins.getFlake (toString ../.) }:
let
  lib = flake.inputs.nixpkgs.lib;

  withThemes = themes:
    let
      system = lib.nixosSystem {
        system = "x86_64-linux";
        modules = [
          flake.nixosModules.default
          {
            services.sysc-greet = { enable = true; inherit themes; };
            boot.loader.grub.enable = false;
            fileSystems."/" = { device = "nodev"; fsType = "tmpfs"; };
            system.stateVersion = "25.11";
          }
        ];
      };
      package = lib.findFirst (p: (p.pname or "") == "sysc-greet")
        (throw "the module does not install sysc-greet")
        system.config.environment.systemPackages;
    in {
      failedAssertions = map (a: a.message) (lib.filter (a: !a.assertion) system.config.assertions);
      inherit (package) postInstall;
    };

  theme = {
    name = "Module Test";
    colors = {
      bg_base = "#1a1a2e"; bg_active = "#2a2a3e"; primary = "#e94560";
      secondary = "#0f3460"; accent = "#16213e"; warning = "#f59e0b";
      danger = "#ef4444"; fg_primary = "#ffffff"; fg_secondary = "#cccccc";
      fg_muted = "#888888"; border_focus = "#e94560"; label_focused = "#ffd0d8";
    };
  };

  fails = value: !(builtins.tryEval (builtins.deepSeq value value)).success;

  installed = withThemes { module-test = theme; };
  replacing = withThemes { void = theme // { name = "Void"; }; };
  duplicate = withThemes { my-void = theme // { name = "void"; }; };

  cases = {
    "installs a theme into the package" =
      installed.failedAssertions == [ ] && lib.hasInfix "module-test.toml" installed.postInstall;
    "replaces a bundled theme named by its file" = replacing.failedAssertions == [ ];
    "rejects two themes with one name" = duplicate.failedAssertions != [ ];
    "rejects a malformed color" =
      fails (withThemes { bad = theme // { colors = theme.colors // { primary = "red"; }; }; }).postInstall;
    "rejects a missing color" =
      fails (withThemes { bad = theme // { colors = removeAttrs theme.colors [ "accent" ]; }; }).postInstall;
    "builds the package as before without themes" =
      !lib.hasInfix "sysc-greet-theme.toml" (withThemes { }).postInstall;
  };

  broken = lib.attrNames (lib.filterAttrs (_: passed: !passed) cases);
in
if broken == [ ] then true
else throw "NixOS module check failed: ${lib.concatStringsSep "; " broken}"

self:
{
  config,
  lib,
  pkgs,
  ...
}:

let
  inherit (lib)
    mkEnableOption
    mkOption
    mkIf
    types
    ;

  cfg = config.services.lum;
  format = pkgs.formats.toml { };
  description = "lum, the multi-user library manager";

  setting =
    type: description:
    mkOption {
      type = types.nullOr type;
      default = null;
      inherit description;
    };

  table =
    description: options:
    mkOption {
      type = types.submodule {
        freeformType = format.type;
        inherit options;
      };
      default = { };
      inherit description;
    };

  # A key left unset must stay out of the file: every key the file sets is
  # locked, and the administrator could no longer change it in lum.
  withoutUnset =
    value:
    if builtins.isAttrs value then
      lib.filterAttrs (_: v: v != null && v != { }) (lib.mapAttrs (_: withoutUnset) value)
    else
      value;

  configFile = format.generate "lum.toml" (withoutUnset cfg.settings);

  addr = if cfg.settings.server.addr != null then cfg.settings.server.addr else ":8080";
  port = lib.toInt (lib.last (lib.splitString ":" addr));

  writablePaths = lib.unique [
    cfg.dataDir
    cfg.settings.storage.data_dir
    (dirOf cfg.settings.database.path)
  ];
in
{
  options.services.lum = {
    enable = mkEnableOption description;

    package = mkOption {
      type = types.package;
      default = self.packages.${pkgs.stdenv.hostPlatform.system}.lum;
      defaultText = lib.literalExpression "lum.packages.\${pkgs.stdenv.hostPlatform.system}.lum";
      description = ''
        The lum package to run. The default is built with the nixpkgs lum's flake
        pins, the one its CI tests, rather than the system's.
      '';
    };

    user = mkOption {
      type = types.str;
      default = "lum";
      description = "User lum runs as. It is created when left as `lum`.";
    };

    group = mkOption {
      type = types.str;
      default = "lum";
      description = "Group lum runs as. It is created when left as `lum`.";
    };

    dataDir = mkOption {
      type = types.str;
      default = "/var/lib/lum";
      description = ''
        Directory where lum keeps its database and stored files, unless
        `settings.database.path` or `settings.storage.data_dir` say otherwise.
      '';
    };

    jwtSecretFile = mkOption {
      type = types.nullOr types.path;
      default = null;
      example = lib.literalExpression ''config.sops.secrets."lum/jwt-secret".path'';
      description = ''
        File holding the secret that signs login tokens, at least 32 bytes, such
        as a sops-nix or agenix secret. systemd hands it to lum as a credential,
        so it may stay readable by root alone and never enters the Nix store.
        Generate it with `openssl rand -base64 32`.
      '';
    };

    secretsFile = mkOption {
      type = types.nullOr types.path;
      default = null;
      example = lib.literalExpression ''config.sops.templates."lum.env".path'';
      description = ''
        Environment file loaded by systemd when lum starts, such as a sops-nix
        template, so its values never enter the Nix store. It may hold
        `LUM_JWT_SECRET`, in place of {option}`services.lum.jwtSecretFile`, and
        any other `LUM_` variable, which overrides the setting it names.
      '';
    };

    openFirewall = mkOption {
      type = types.bool;
      default = false;
      description = "Whether to open the port lum listens on, from `settings.server.addr`.";
    };

    settings = mkOption {
      default = { };
      description = ''
        lum's configuration file, as in `lum.example.toml`. Leave a setting unset
        to keep lum's default: every setting given here is locked, and the
        administrator can no longer change it in lum. Secrets never go here,
        since the file is in the Nix store: use
        {option}`services.lum.jwtSecretFile` or
        {option}`services.lum.secretsFile`.
      '';
      example = {
        instance.name = "Biblioteca de Alexandria";
        auth.registration = "open";
        metadata.sources = [ ];
      };
      type = types.submodule {
        freeformType = format.type;
        options = {
          log_level = setting (types.enum [
            "debug"
            "info"
            "warn"
            "error"
            "fatal"
          ]) "How much lum logs. lum's default is `info`.";

          instance = table "The instance." {
            name = setting types.str ''
              What clients show for this lum, such as the name of the library that
              runs it, at most 100 characters. lum's default is `lum`.
            '';
          };

          server = table "The HTTP server." {
            addr = setting types.str "Address lum listens on. lum's default is `:8080`.";
            max_upload_size = setting types.ints.positive ''
              Largest upload lum accepts, in bytes. lum's default is 512 MiB.
            '';
          };

          database = table "The SQLite database." {
            path = mkOption {
              type = types.str;
              default = "${cfg.dataDir}/lum.db";
              defaultText = lib.literalExpression ''"''${config.services.lum.dataDir}/lum.db"'';
              description = "SQLite database file.";
            };
          };

          storage = table "The stored files." {
            data_dir = mkOption {
              type = types.str;
              default = "${cfg.dataDir}/data";
              defaultText = lib.literalExpression ''"''${config.services.lum.dataDir}/data"'';
              description = "Root directory of the stored files.";
            };
          };

          auth = table "Accounts and login." {
            jwt_ttl = setting types.str ''
              How long a login lasts, as a Go duration such as `24h` or `30m`.
              lum's default is `24h`.
            '';
            registration =
              setting
                (types.enum [
                  "open"
                  "invitations"
                  "admin_invitations"
                  "closed"
                ])
                "Who may create an account: anyone (`open`), whoever holds an invitation link from any user (`invitations`) or from the administrator (`admin_invitations`), or only the administrator, who creates them (`closed`, lum's default).";
            user_visibility = setting (types.enum [
              "public"
              "private"
              "user_choice"
            ]) "Whether users see one another. lum's default is `user_choice`.";
          };

          documents = table "Documents." {
            download = setting (types.enum [
              "allowed"
              "forbidden"
              "owner_choice"
            ]) "Whether users may download the whole files they see. lum's default is `owner_choice`.";
            identification = setting (types.enum [
              "admin"
              "owner"
              "owner_choice"
              "everyone"
            ]) "Who may say by hand which book a document they see is. lum's default is `owner_choice`.";
          };

          reading = table "Readings." {
            visibility = setting (types.enum [
              "user_choice"
              "private"
            ]) "Whether users see one another's status, rating and progress. lum's default is `user_choice`.";
          };

          annotations = table "Highlights and notes." {
            visibility = setting (types.enum [
              "user_choice"
              "private"
            ]) "Whether users see one another's public highlights and notes. lum's default is `user_choice`.";
          };

          library = table "Where stored files go." {
            layout = setting (types.enum [
              "organized"
              "fixed"
              "flat"
            ]) "How files are placed. lum's default is `organized`.";
            template = setting types.str ''
              Where the layout places a cataloged file, with the fields `{author}`,
              `{authors}`, `{work}`, `{title}`, `{subtitle}`, `{part}`, `{language}`,
              `{publisher}`, `{year}`, `{isbn}` and `{translator}`. lum's default is
              `{author}/{work}/{title}. {part} ({language}, {publisher}, {year})`.
            '';
          };

          metadata = table "External catalogs." {
            sources = setting (types.listOf (types.enum [ "openlibrary" ])) ''
              Catalogs that fill in what a file leaves out, in order of preference;
              `[ ]` turns lookups off. lum's default is `[ "openlibrary" ]`.
            '';
          };

          reader = table "The reader." {
            fetch_ahead = setting types.ints.unsigned ''
              How many pages forward the reader may fetch beyond the one shown.
              lum's default is 10.
            '';
            fetch_behind = setting types.ints.unsigned ''
              How many pages back the reader may fetch beyond the one shown.
              lum's default is 5.
            '';
          };
        };
      };
    };
  };

  config = mkIf cfg.enable {
    assertions = [
      {
        assertion = cfg.jwtSecretFile != null || cfg.secretsFile != null;
        message = "services.lum needs jwtSecretFile, or a secretsFile that sets LUM_JWT_SECRET.";
      }
      {
        assertion = !(cfg.settings.auth ? jwt_secret || cfg.settings.auth ? jwt_secret_file);
        message = "services.lum.settings would put the JWT secret in the Nix store: use services.lum.jwtSecretFile instead.";
      }
    ];

    users.users = mkIf (cfg.user == "lum") {
      lum = {
        isSystemUser = true;
        inherit (cfg) group;
        home = cfg.dataDir;
      };
    };

    users.groups = mkIf (cfg.group == "lum") { lum = { }; };

    systemd.tmpfiles.settings."10-lum" = lib.genAttrs writablePaths (_: {
      d = {
        inherit (cfg) user group;
        mode = "0750";
      };
    });

    networking.firewall.allowedTCPPorts = mkIf cfg.openFirewall [ port ];

    systemd.services.lum = {
      inherit description;
      wantedBy = [ "multi-user.target" ];
      # Metadata lookups reach external catalogs.
      wants = [ "network-online.target" ];
      after = [ "network-online.target" ];
      restartTriggers = lib.optional (cfg.secretsFile != null) cfg.secretsFile;

      environment = {
        LUM_CONFIG_FILE = configFile;
      }
      // lib.optionalAttrs (cfg.jwtSecretFile != null) {
        LUM_JWT_SECRET_FILE = "%d/jwt-secret";
      };

      serviceConfig = {
        ExecStart = lib.getExe cfg.package;
        User = cfg.user;
        Group = cfg.group;
        WorkingDirectory = cfg.dataDir;
        LoadCredential = lib.optional (cfg.jwtSecretFile != null) "jwt-secret:${cfg.jwtSecretFile}";
        EnvironmentFile = lib.optional (cfg.secretsFile != null) cfg.secretsFile;
        Restart = "on-failure";
        RestartSec = 5;
        # lum gives open requests and running jobs 30 seconds when it stops.
        TimeoutStopSec = 60;

        ReadWritePaths = writablePaths;
        UMask = "0027";
        AmbientCapabilities = lib.optional (port < 1024) "CAP_NET_BIND_SERVICE";
        CapabilityBoundingSet = lib.optional (port < 1024) "CAP_NET_BIND_SERVICE";
        NoNewPrivileges = true;
        PrivateTmp = true;
        PrivateDevices = true;
        PrivateUsers = port >= 1024;
        ProtectSystem = "strict";
        ProtectHome = true;
        ProtectClock = true;
        ProtectHostname = true;
        ProtectKernelLogs = true;
        ProtectKernelModules = true;
        ProtectKernelTunables = true;
        ProtectControlGroups = true;
        ProtectProc = "invisible";
        ProcSubset = "pid";
        RestrictAddressFamilies = [
          "AF_INET"
          "AF_INET6"
          "AF_UNIX"
        ];
        RestrictNamespaces = true;
        RestrictRealtime = true;
        RestrictSUIDSGID = true;
        RemoveIPC = true;
        LockPersonality = true;
        MemoryDenyWriteExecute = true;
        SystemCallArchitectures = "native";
        SystemCallFilter = [
          "@system-service"
          "~@privileged"
        ];
      };
    };
  };
}

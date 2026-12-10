{
  description = "OpenSatelliteProject SatHelperApp — GOES LRIT/HRIT demodulator, decoder, and XRIT toolkit";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [ "x86_64-linux" "aarch64-linux" "x86_64-darwin" "aarch64-darwin" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (pkgs:
        let
          version = pkgs.lib.strings.trim (builtins.readFile ./version);
          rev = self.shortRev or self.dirtyShortRev or "dirty";
          ldflags = [
            "-s" "-w"
            "-X github.com/opensatelliteproject/SatHelperApp.VersionString=${version}"
            "-X github.com/opensatelliteproject/SatHelperApp.RevString=${rev}"
          ];
          subPackages = [
            "cmd/SatHelperApp"
            "cmd/demuxReplay"
            "cmd/xritparse"
            "cmd/xritcat"
            "cmd/xritimg"
            "cmd/xritpdcs"
            "cmd/MultiSegmentDump"
            "cmd/rpcClient"
          ];
          vendorHash = "sha256-mPghrE81kdFSRKjkH9+9BDJQVMjZXDmWMUaQPH2jVAM=";

          mkSatHelperApp = { enableSDR ? false }: pkgs.buildGoModule {
            pname = if enableSDR then "sathelperapp-sdr" else "sathelperapp";
            inherit version ldflags subPackages vendorHash;
            src = self;

            env.CGO_ENABLED = if enableSDR then "1" else "0";
            tags = pkgs.lib.optionals enableSDR [ "airspy" "rtlsdr" "limesdr" ];

            nativeBuildInputs = pkgs.lib.optionals enableSDR [ pkgs.pkg-config ];
            buildInputs = pkgs.lib.optionals enableSDR [
              pkgs.airspy
              pkgs.rtl-sdr
              pkgs.limesuite
              pkgs.libusb1
            ];

            # Skip hardware SWIG test packages during sandboxed build
            doCheck = false;

            postInstall = ''
              mv $out/bin/demuxReplay $out/bin/DemuxReplay
              mv $out/bin/MultiSegmentDump $out/bin/SatHelperDump
              mv $out/bin/rpcClient $out/bin/SatHelperClient
            '';

            meta = with pkgs.lib; {
              description = "GOES LRIT/HRIT satellite demodulator, decoder, and XRIT processing tools";
              homepage = "https://github.com/opensatelliteproject/SatHelperApp";
              license = licenses.mit;
              mainProgram = "SatHelperApp";
            };
          };
        in
        {
          default = mkSatHelperApp { enableSDR = false; };
          sathelperapp = mkSatHelperApp { enableSDR = false; };
          sathelperapp-sdr = mkSatHelperApp { enableSDR = true; };
        });

      apps = forAllSystems (pkgs: {
        default = {
          type = "app";
          program = "${self.packages.${pkgs.system}.default}/bin/SatHelperApp";
        };
      });

      devShells = forAllSystems (pkgs:
        let
          baseTools = with pkgs; [
            go
            gnumake
            git
            golangci-lint
            protobuf
            protoc-gen-go
            protoc-gen-go-grpc
          ];
        in
        {
          default = pkgs.mkShell {
            packages = baseTools;
          };

          sdr = pkgs.mkShell {
            packages = baseTools ++ (with pkgs; [
              pkg-config
              swig
              airspy
              rtl-sdr
              limesuite
              libusb1
            ]);
          };
        });
    };
}

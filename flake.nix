{
    description = "boot.dev go dev shell";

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
            forEachSystem = nixpkgs.lib.genAttrs supportedSystems;

        in {
            devShells = forEachSystem (system: 
                let
                    pkgs = import nixpkgs { inherit system; };
                in {
                    default = pkgs.mkShell {
                        packages = with pkgs; [
                            go
                            goose
                            sqlc
                            bootdev-cli
                            postgresql_17
                        ];

                        shellHook = ''
                            export PGDATA="$PWD/.postgres-data"
                            export PGSOCK="$PWD/.postgres-sock"
                            mkdir -p "$PGSOCK"

                            # Start local Postgres without requiring a password
                            pg_start() {
                                if [ ! -d "$PGDATA" ]; then
                                    initdb -D "$PGDATA" -U postgres --auth=trust --encoding=UTF8
                                fi
                                pg_ctl -D "$PGDATA" -l "$PGDATA/postgres.log" -o "-k $PGSOCK -h localhost -p 5432" start
                            }

                            # Stop local Postgres cleanly
                            pg_stop() {
                                pg_ctl -D "$PGDATA" -m fast stop || true
                            }


                            echo "boot.dev and go dev environment ready!"
                            go version
                            bootdev --version
                        '';
                    };
                }
            );
        };
}

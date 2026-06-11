{ pkgs ? import <nixpkgs> {} }:

pkgs.mkShell {
  name = "computer-enhance";
  NIX_SHELL_NAME = "computer-enhance";

  buildInputs = with pkgs; [
    go
    gopls
    nasm
    tinyxxd
    just
  ];
}

(specifications->manifest
 (list
  ;; Go build
  "go"

  ;; cool-retro-term Qt6 build
  "gcc-toolchain"
  "qtbase"
  "qtdeclarative"
  "qt5compat"
  "qtshadertools"
  "qttools"
  "qtwayland"
  "make"
  "pkg-config"

  ;; Hook runtime
  "socat"
  "jq"

  ;; Audio
  "mpv"))

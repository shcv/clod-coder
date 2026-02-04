(use-modules (guix packages)
             (guix build-system go)
             (guix gexp)
             (guix git)
             ((guix licenses) #:prefix license:))

(package
  (name "clod-coder")
  (version "0.1.0")
  (source
   (local-file "." "clod-coder-checkout"
               #:recursive? #t
               #:select? (git-predicate (current-source-directory))))
  (build-system go-build-system)
  (arguments
   (list
    #:import-path "github.com/shcv/clod-coder/cmd/clod-coder"
    #:unpack-path "github.com/shcv/clod-coder"
    #:install-source? #f
    #:phases
    #~(modify-phases %standard-phases
        (add-after 'install 'install-hook
          (lambda* (#:key outputs #:allow-other-keys)
            (let* ((out (assoc-ref outputs "out"))
                   (bin (string-append out "/bin"))
                   (src "src/github.com/shcv/clod-coder"))
              (invoke "go" "build"
                      "-o" (string-append bin "/clod-coder-hook")
                      (string-append src "/cmd/clod-coder-hook"))))))))
  (home-page "https://github.com/shcv/clod-coder")
  (synopsis "Hacking minigame that integrates with Claude Code")
  (description
   "A hackertyper-style TUI game that hooks into Claude Code tool calls
via a Unix socket or TCP, turning coding sessions into a hacking minigame.")
  (license license:gpl3+))

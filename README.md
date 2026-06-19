# ptree-cli

Process tree renderer: reads `/proc` and prints parent chains filtered by
name and depth.

    go build -o ptree .
    ./ptree --name node --depth 3

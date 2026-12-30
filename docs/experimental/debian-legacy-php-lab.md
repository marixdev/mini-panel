# Debian legacy PHP profile experiment

This is an isolated test branch, not a merge into the passing RC. It tests
all nine legacy PHP versions on booted Debian 13 AMD64, using the actual
installer and two websites, shared CLI, a private systemd master/socket,
reboot, reset and deletion. It includes the exact legacy ionCube24 alias fix
being tested on EL. Ubuntu, Debian 12 and ARM64 are separate follow-up
coverage. The 2 GiB guest is for runtime compatibility, not minimum RAM.

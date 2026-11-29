#!/bin/bash -e


cat >> "${ROOTFS_DIR}/boot/firmware/config.txt" <<- 'EOF'

# for carpihat canbus
dtparam=spi=on
dtoverlay=mcp2515-can0,oscillator=8000000,interrupt=23
dtoverlay=spi-bcm2835-overlay

# for carpihat real time clock
dtoverlay=i2c-rtc,ds1307

# carpihat, change reverse pin
dtoverlay=spi0-cs,cs1_pin=24

# full power to usb 
usb_max_current_enable=1

EOF

cat >> "${ROOTFS_DIR}/etc/rc.local" <<EOF

echo ds1307 0x68 > /sys/class/i2c-adapter/i2c-1/new_device
sudo hwclock -s
date


EOF

# chroot 

on_chroot << EOF

# Enable I2C (0 = enable, 1 = disable)
SUDO_USER="${FIRST_USER_NAME}" raspi-config nonint do_i2c 0

EOF
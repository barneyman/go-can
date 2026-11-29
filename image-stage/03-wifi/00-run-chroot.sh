#!/bin/bash -e

WIFI_COUNTRY="AU"

raspi-config nonint do_wifi_country "$WIFI_COUNTRY"

: "${SSID1:?SSID1 must be set in the pi-gen config}"
: "${SSID2:?SSID2 must be set in the pi-gen config}"
: "${PSK1:?PSK1 must be set in the pi-gen config}"
: "${PSK2:?PSK2 must be set in the pi-gen config}"

install -d -m 0700 /etc/NetworkManager/system-connections

nmcli --offline connection add type wifi ifname wlan0 \
  con-name "$SSID1" \
  ssid "$SSID1" \
  wifi-sec.key-mgmt wpa-psk \
  wifi-sec.psk "$PSK1" \
  connection.autoconnect yes \
  > /etc/NetworkManager/system-connections/go-can-wifi-1.nmconnection
chmod 0600 /etc/NetworkManager/system-connections/go-can-wifi-1.nmconnection

nmcli --offline connection add type wifi ifname wlan0 \
  con-name "$SSID2" \
  ssid "$SSID2" \
  wifi-sec.key-mgmt wpa-psk \
  wifi-sec.psk "$PSK2" \
  connection.autoconnect yes \
  > /etc/NetworkManager/system-connections/go-can-wifi-2.nmconnection
chmod 0600 /etc/NetworkManager/system-connections/go-can-wifi-2.nmconnection

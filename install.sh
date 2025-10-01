#!/usr/bin/env bash

set -e

PROJECT_DIR="$(dirname "${BASH_SOURCE[0]}")"

echo "Building application..."
(cd "$PROJECT_DIR/src" && go build -o "../build/mqtt-monitor" "main.go")

echo "Installing application..."

# If it already exists, uninstall the service first
if [ -d "$HOME/.mqtt-monitor" ]; then
    echo "Existing installation found."
    echo "Stopping existing service..."
    sudo "$HOME/.mqtt-monitor/mqtt-monitor" -service stop || true
    echo "Uninstalling existing service..."
    sudo "$HOME/.mqtt-monitor/mqtt-monitor" -service uninstall || true
fi

echo "Creating installation directory... (if not exists)"
mkdir -p "$HOME/.mqtt-monitor"
echo "Copying files..."
cp -f "$PROJECT_DIR/build/mqtt-monitor" "$HOME/.mqtt-monitor/mqtt-monitor"

# check if mqtt.json exists, if not create a default one
if [ ! -f "$HOME/.mqtt-monitor/mqtt.json" ]; then
    echo "Creating default configuration file..."
    cp "$PROJECT_DIR/mqtt.json" "$HOME/.mqtt-monitor/mqtt.json"
fi


# install the service
echo "Installing service..."
sudo "$HOME/.mqtt-monitor/mqtt-monitor" -service install
echo "Starting service..."
sudo "$HOME/.mqtt-monitor/mqtt-monitor" -service start

echo "Installation complete."

#!/usr/bin/env bash

set -e

echo "======================================="
echo "Enterprise Platform Bootstrap"
echo "======================================="

echo "Checking Go..."
go version

echo "Checking Docker..."
docker --version

echo "Checking Git..."
git --version

echo "Bootstrap completed."
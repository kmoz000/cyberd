#!/bin/bash
# Quick test script - runs e2e tests from project root

cd "$(dirname "$0")/e2e"
exec make "$@"

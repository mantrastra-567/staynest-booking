#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
[ -f backend/.env ] || cp backend/.env.example backend/.env
[ -f frontend/.env ] || cp frontend/.env.example frontend/.env
[ -f admin/.env ] || cp admin/.env.example admin/.env
echo "Starting StayNest on Backend :5102, Frontend :3102, Admin :4102..."
npm start

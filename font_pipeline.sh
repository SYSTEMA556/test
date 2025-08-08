#!/bin/bash
mkdir -p build/assets/fonts
npx woff2_compress node_modules/@fontsource/inter/files/inter-400-normal.woff2
mv inter-400-normal.woff2 build/assets/fonts/

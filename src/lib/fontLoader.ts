// src/lib/fontLoader.ts
export function loadFont() {
  const font = new FontFace('Inter', 'url(/assets/fonts/inter-400-normal.woff2)');
  font.load().then(() => document.fonts.add(font));
}

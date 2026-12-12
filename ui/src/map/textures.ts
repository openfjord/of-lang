// Textures for the 2.5D hexagon map, drawn once on a canvas and used as image patterns: a fine
// grain for the board, and wood for the table under it. They come from a seeded random source,
// so they look the same every time.

// A small seeded random source (mulberry32), so a texture is the same on every load.
function randomOf(seed: number): () => number {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = a;
    t = Math.imul(t ^ (t >>> 15), t | 1);
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// Smooth noise on a grid of `cells` by `cells`, wrapping at the edges so the texture tiles.
function noiseOf(cells: number, random: () => number): (x: number, y: number) => number {
  const grid = Array.from({ length: cells * cells }, random);
  const at = (i: number, j: number) =>
    grid[(((j % cells) + cells) % cells) * cells + (((i % cells) + cells) % cells)] ?? 0;
  const ease = (t: number) => t * t * (3 - 2 * t);
  return (x, y) => {
    const i = Math.floor(x);
    const j = Math.floor(y);
    const u = ease(x - i);
    const v = ease(y - j);
    const top = at(i, j) * (1 - u) + at(i + 1, j) * u;
    const bottom = at(i, j + 1) * (1 - u) + at(i + 1, j + 1) * u;
    return top * (1 - v) + bottom * v;
  };
}

function canvasOf(size: number): [HTMLCanvasElement, CanvasRenderingContext2D] | undefined {
  const canvas = document.createElement("canvas");
  canvas.width = size;
  canvas.height = size;
  const context = canvas.getContext("2d");
  return context === null ? undefined : [canvas, context];
}

/** A fine grain, light and dark specks on transparent, as a data URL: for the board's surface */
export function grainOf(size = 160, seed = 7): string {
  const made = canvasOf(size);
  if (made === undefined) return "";
  const [canvas, context] = made;
  const image = context.createImageData(size, size);
  const random = randomOf(seed);
  for (let i = 0; i < size * size; i++) {
    const light = random() > 0.5;
    const v = light ? 255 : 0;
    image.data[i * 4] = v;
    image.data[i * 4 + 1] = v;
    image.data[i * 4 + 2] = v;
    image.data[i * 4 + 3] = Math.round(random() * (light ? 14 : 22));
  }
  context.putImageData(image, 0, 0);
  return canvas.toDataURL();
}

/** Wood grain, warm and dark, as a data URL: for the table under the board */
export function woodOf(size = 512, seed = 11): string {
  const made = canvasOf(size);
  if (made === undefined) return "";
  const [canvas, context] = made;
  const image = context.createImageData(size, size);
  const random = randomOf(seed);
  const wobble = noiseOf(8, random);
  const fine = noiseOf(64, random);
  for (let y = 0; y < size; y++)
    for (let x = 0; x < size; x++) {
      const u = (x / size) * 8;
      const v = (y / size) * 8;
      // Rings run across the board, bent by a slow wobble, with fine streaks along them.
      const ring = Math.sin((y / size) * Math.PI * 2 * 9 + wobble(u, v) * 7);
      const streak = fine((x / size) * 64 * 0.15, (y / size) * 64);
      const t = 0.55 + 0.25 * ring + 0.25 * (streak - 0.5);
      const i = (y * size + x) * 4;
      image.data[i] = Math.round(70 + 60 * t);
      image.data[i + 1] = Math.round(42 + 36 * t);
      image.data[i + 2] = Math.round(22 + 18 * t);
      image.data[i + 3] = 255;
    }
  context.putImageData(image, 0, 0);
  return canvas.toDataURL();
}

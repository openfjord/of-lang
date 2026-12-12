// Textures for the 2.5D hexagon map, drawn once on a canvas and used as image patterns: a fine
// grain for the board. They come from a seeded random source, so they look the same every time.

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

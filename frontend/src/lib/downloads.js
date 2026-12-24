// Let active requests finish after Stop, without starting more downloads.
export async function processTracks(tracks, limit, stopped, read) {
  let index = 0;
  async function worker() {
    while (index < tracks.length && !stopped()) {
      await read(tracks[index++]);
    }
  }
  await Promise.all(
    Array.from({ length: Math.min(limit, tracks.length) }, worker),
  );
}

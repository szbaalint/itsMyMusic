import { useEffect, useRef, useState } from "react";
import { dropPosition } from "../lib/playlists.js";

// Track the insertion line on the scroll container. Individual rows may be
// unmounted by the virtual grid while the pointer scrolls past the viewport.
export function useTrackDrag(ref, rows, rowHeight, moveTrack) {
  const [drag, setDrag] = useState(null);
  const cleanup = useRef(null);
  useEffect(() => () => cleanup.current?.(), [rows]);

  return [
    drag,
    (event, from) => {
      if (
        !moveTrack ||
        event.button !== 0 ||
        !event.isPrimary ||
        rows.length < 2
      )
        return;
      const grid = ref.current;
      const header = grid.querySelector(".headrow").offsetHeight;
      const startY = event.clientY;
      let y = startY,
        x = event.clientX,
        gap = null,
        frame = 0;
      function update() {
        const rect = grid.getBoundingClientRect();
        const top = rect.top + header,
          bottom = rect.top + grid.clientHeight;
        if (
          x < rect.left ||
          x > rect.right ||
          y < rect.top ||
          y > rect.bottom
        ) {
          gap = null;
          setDrag(null);
          return;
        }
        const speed = y < top + 18 ? -9 : y > bottom - 18 ? 9 : 0;
        const before = grid.scrollTop;
        grid.scrollTop += speed;
        gap = Math.max(
          0,
          Math.min(
            rows.length,
            Math.round((grid.scrollTop + y - top) / rowHeight),
          ),
        );
        setDrag({ from, gap });
        if (before !== grid.scrollTop) frame = requestAnimationFrame(update);
      }
      function move(e) {
        if (e.pointerId !== event.pointerId) return;
        if (gap === null && Math.abs(e.clientY - startY) < 5) return;
        x = e.clientX;
        y = e.clientY;
        cancelAnimationFrame(frame);
        update();
      }
      function cancel() {
        cancelAnimationFrame(frame);
        window.removeEventListener("pointermove", move);
        window.removeEventListener("pointerup", finish);
        window.removeEventListener("pointercancel", cancel);
        window.removeEventListener("blur", cancel);
        window.removeEventListener("keydown", key, true);
        cleanup.current = null;
        setDrag(null);
      }
      function key(e) {
        if (e.key === "Escape") {
          e.stopPropagation();
          cancel();
        }
      }
      function finish(e) {
        if (e.pointerId !== event.pointerId) return;
        cancel();
        if (gap === null) return;
        const position = dropPosition(rows, from, gap);
        if (position) moveTrack(rows[from], position);
      }
      cleanup.current = cancel;
      window.addEventListener("pointermove", move);
      window.addEventListener("pointerup", finish);
      window.addEventListener("pointercancel", cancel);
      window.addEventListener("blur", cancel);
      window.addEventListener("keydown", key, true);
    },
  ];
}

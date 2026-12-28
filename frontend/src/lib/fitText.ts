export function fitText(node: HTMLElement, maxFontSize: number = 60) {
    const container = node.parentElement;
    if (!container) return;

    let frame = 0;
    let currentMax = maxFontSize;

    const fit = () => {
        cancelAnimationFrame(frame);
        frame = requestAnimationFrame(() => {
            let min = 14;
            let max = currentMax;
            let best = min;

            while (min <= max) {
                const size = Math.floor((min + max) / 2);
                node.style.fontSize = `${size}px`;

                if (
                    node.scrollHeight <= container.clientHeight &&
                    node.scrollWidth <= container.clientWidth
                ) {
                    best = size;
                    min = size + 1;
                } else {
                    max = size - 1;
                }
            }

            node.style.fontSize = `${best}px`;
        });
    };

    const resizeObserver = new ResizeObserver(fit);
    resizeObserver.observe(container);
    const mutationObserver = new MutationObserver(fit);
    mutationObserver.observe(node, {
        childList: true,
        characterData: true,
        subtree: true,
    });
    fit();

    return {
        update(nextMaxFontSize: number = 60) {
            currentMax = nextMaxFontSize;
            fit();
        },
        destroy() {
            cancelAnimationFrame(frame);
            resizeObserver.disconnect();
            mutationObserver.disconnect();
        },
    };
}

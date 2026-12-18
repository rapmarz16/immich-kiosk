/** Text sizes to try, largest first. */
const SCALES = [1, 0.9, 0.8, 0.7];

/**
 * Fits the birthday banner between the clock and weather, again whenever
 * either of them changes size.
 */
export function initBirthday(): void {
    const container = document.getElementById("birthday-container");
    if (!container) return;

    const refit = () => fitBanner(container);

    container.addEventListener("htmx:afterSwap", refit);
    window.addEventListener("resize", refit);
    document.fonts?.ready.then(refit);

    const observer = new ResizeObserver(refit);
    for (const id of ["clock", "weather-container"]) {
        const element = document.getElementById(id);
        if (element) observer.observe(element);
    }
}

/**
 * Tries each line of the message unwrapped, then wrapped onto two lines, then
 * smaller text. If none of them fit beside the clock and weather, the banner
 * goes below them.
 */
function fitBanner(container: HTMLElement): void {
    const banner = container.querySelector<HTMLElement>(".birthday");
    const message = container.querySelector<HTMLElement>(".birthday--message");
    const screenWidth = container.clientWidth;
    if (!banner || !message || screenWidth === 0) return;

    banner.style.top = "";

    // Birthdays and anniversaries each have a line.
    const lines = message.querySelectorAll("br").length + 1;

    const gap = rootFontSize();
    const clock = contentRect(document.getElementById("clock"));
    const weather = contentRect(document.getElementById("weather-container"));

    // Rounded, so the banner stays still while the seconds tick.
    const left = clock ? Math.ceil(clock.right / gap) * gap + gap : gap;
    const right = weather ? weather.left - gap : screenWidth - gap;

    if (
        !fitWidth(banner, message, 1, lines, lines, right - left) &&
        !SCALES.some((scale) =>
            fitWidth(banner, message, scale, lines, lines * 2, right - left),
        )
    ) {
        const width = screenWidth - gap * 2;
        if (
            !SCALES.some((scale) =>
                fitWidth(banner, message, scale, lines, lines * 2, width),
            )
        )
            fitWidth(
                banner,
                message,
                SCALES[SCALES.length - 1],
                lines,
                Number.POSITIVE_INFINITY,
                width,
            );

        const below = Math.max(clock?.bottom ?? 0, weather?.bottom ?? 0);
        banner.style.top = `${below + banner.offsetTop}px`;
        banner.style.left = `${(screenWidth - banner.offsetWidth) / 2}px`;
    } else {
        // In the middle of the screen, or as close to it as fits.
        const centred = (screenWidth - banner.offsetWidth) / 2;
        const furthest = right - banner.offsetWidth;
        banner.style.left = `${Math.max(left, Math.min(centred, furthest))}px`;
    }
}

/**
 * Sizes the banner and returns whether the message, which has the given number
 * of lines, fits in maxLines. With no more lines to spare, they don't wrap.
 */
function fitWidth(
    banner: HTMLElement,
    message: HTMLElement,
    scale: number,
    lines: number,
    maxLines: number,
    maxWidth: number,
): boolean {
    if (maxWidth <= 0) return false;

    banner.style.fontSize = `${1.25 * scale}rem`;
    banner.style.maxWidth = `${maxWidth}px`;
    message.style.width = "";
    message.style.whiteSpace = maxLines === lines ? "nowrap" : "";

    const text = contentRect(message);
    if (!text) return false;

    const lineHeight = Number.parseFloat(getComputedStyle(message).lineHeight);
    const fits =
        text.height < lineHeight * (maxLines + 0.5) &&
        text.width <= message.clientWidth + 1;

    // Wrapped text leaves a space at the sides, so close it up.
    message.style.width = `${Math.ceil(text.width)}px`;

    return fits;
}

function rootFontSize(): number {
    return Number.parseFloat(
        getComputedStyle(document.documentElement).fontSize,
    );
}

/** Returns the area an element's content covers, or null if it has none. */
function contentRect(element: Element | null): DOMRect | null {
    if (!element) return null;

    const range = document.createRange();
    range.selectNodeContents(element);

    const rect = range.getBoundingClientRect();
    return rect.width > 0 && rect.height > 0 ? rect : null;
}

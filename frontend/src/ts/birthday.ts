import { drawBalloons } from "./birthday-balloons";
import { contentRect, svgPath } from "./birthday-utils";

/** Text sizes to try, largest first. */
const SCALES = [1, 0.9, 0.8, 0.7];

const FLAG_COLOURS = ["#D4537E", "#EF9F27", "#1D9E75", "#378ADD"];

/**
 * Fits the birthday banner between the clock and weather, and adds balloons to
 * the photos. Both are redone when anything they have to fit around changes.
 */
export function initBirthday(): void {
    const container = document.getElementById("birthday-container");
    if (!container) return;

    const refit = () => {
        fitBanner(container);
        drawBalloons();
    };

    container.addEventListener("htmx:afterSwap", refit);
    window.addEventListener("resize", refit);
    document.fonts?.ready.then(refit);

    const observer = new ResizeObserver(refit);
    for (const id of ["clock", "weather-container"]) {
        const element = document.getElementById(id);
        if (element) observer.observe(element);
    }

    const kiosk = document.getElementById("kiosk");
    if (kiosk)
        new MutationObserver(drawBalloons).observe(kiosk, { childList: true });
}

/**
 * Tries one line of text, then two, then smaller text. If none of them fit
 * beside the clock and weather, the banner goes below them.
 */
function fitBanner(container: HTMLElement): void {
    const banner = container.querySelector<HTMLElement>(".birthday");
    const message = container.querySelector<HTMLElement>(".birthday--message");
    const screenWidth = container.clientWidth;
    if (!banner || !message || screenWidth === 0) return;

    banner.style.top = "";

    const gap = rootFontSize();
    const clock = contentRect(document.getElementById("clock"));
    const weather = contentRect(document.getElementById("weather-container"));

    // Rounded, so the banner stays still while the seconds tick.
    const left = clock ? Math.ceil(clock.right / gap) * gap + gap : gap;
    const right = weather ? weather.left - gap : screenWidth - gap;

    if (
        !fitWidth(banner, message, 1, 1, right - left) &&
        !SCALES.some((scale) =>
            fitWidth(banner, message, scale, 2, right - left),
        )
    ) {
        const width = screenWidth - gap * 2;
        if (!SCALES.some((scale) => fitWidth(banner, message, scale, 2, width)))
            fitWidth(
                banner,
                message,
                SCALES[SCALES.length - 1],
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

    drawBunting(banner);
}

/** Sizes the banner and returns whether the message fits in maxLines. */
function fitWidth(
    banner: HTMLElement,
    message: HTMLElement,
    scale: number,
    maxLines: number,
    maxWidth: number,
): boolean {
    if (maxWidth <= 0) return false;

    banner.style.fontSize = `${1.25 * scale}rem`;
    banner.style.maxWidth = `${maxWidth}px`;
    message.style.width = "";
    message.style.whiteSpace = maxLines === 1 ? "nowrap" : "";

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

/** Draws a string of flags along the bottom of the banner. */
function drawBunting(banner: HTMLElement): void {
    const bunting = banner.querySelector<SVGElement>(".birthday--bunting");
    if (!bunting) return;

    const em = Number.parseFloat(getComputedStyle(banner).fontSize);
    const start = em * 1.5;
    const length = banner.offsetWidth - start * 2;
    const sag = em * 0.4;
    const flag = em * 0.45;
    const count = Math.max(1, Math.floor(length / (em * 1.5)));

    const string = svgPath(
        `M${start} 0Q${start + length / 2} ${sag * 2} ${start + length} 0`,
    );
    string.setAttribute("fill", "none");
    string.setAttribute("stroke", "#fff");
    string.setAttribute("stroke-width", `${em * 0.08}`);

    const flags = Array.from({ length: count }, (_, i) => {
        const along = (i + 0.5) / count;
        const x = start + along * length;
        const y = sag * 4 * along * (1 - along);
        const path = svgPath(
            `M${x - flag} ${y}H${x + flag}L${x} ${y + flag * 1.75}Z`,
        );
        path.setAttribute("fill", FLAG_COLOURS[i % FLAG_COLOURS.length]);
        return path;
    });

    bunting.replaceChildren(string, ...flags);
}

function rootFontSize(): number {
    return Number.parseFloat(
        getComputedStyle(document.documentElement).fontSize,
    );
}

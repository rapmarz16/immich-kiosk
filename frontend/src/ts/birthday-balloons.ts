import { contentRect, svgElement } from "./birthday-utils";

type Point = { x: number; y: number };
type Box = { x1: number; y1: number; x2: number; y2: number };
type Face = Box & { id: string };
type Person = { id: string; name: string };

type Balloon = {
    centre: Point;
    radius: number;
    /** Start, bend and end of the string. The end is beside the head. */
    string: [Point, Point, Point];
    /** A small balloon only has the name if it is as big as the photo details. */
    small: boolean;
};

/** Each birthday person has their own colour, in the order of the banner. */
const COLOURS = ["#D4537E", "#378ADD", "#1D9E75", "#7F77DD", "#C2571A"];

/** Height of a balloon compared to its width. */
const STRETCH = 1.18;

/** Widest a name can be, compared to the radius. */
const NAME_WIDTH = 1.6;

const SMALL_BALLOON = 0.6;

/**
 * Where to try a balloon, best first. side is above the head (0), or to its
 * right (1) or left (-1). drop is how far down the face the string ends. A
 * level balloon is beside the face, for faces too near the top of the screen.
 */
const SPOTS = [
    { side: 0, drop: 0, level: false },
    { side: 1, drop: 0, level: false },
    { side: -1, drop: 0, level: false },
    { side: 1, drop: 0.9, level: false },
    { side: -1, drop: 0.9, level: false },
    // Level with the face, with the string down to the shoulder.
    { side: 1, drop: 0, level: true },
    { side: -1, drop: 0, level: true },
];

/** Draws balloons on every photo, replacing any that are already there. */
export function drawBalloons(): void {
    const people = birthdayPeople();

    for (const layer of document.querySelectorAll<HTMLElement>(
        ".birthday--balloons",
    )) {
        layer.replaceChildren();
        if (people.length > 0) drawOnPhoto(layer, people);
    }
}

function birthdayPeople(): Person[] {
    const banner = document.querySelector<HTMLElement>(".birthday");
    return JSON.parse(banner?.dataset.people ?? "[]");
}

function drawOnPhoto(layer: HTMLElement, people: Person[]): void {
    const faces: Face[] = JSON.parse(layer.dataset.faces ?? "[]");
    if (!people.some((person) => faces.some((face) => face.id === person.id)))
        return;

    const image =
        layer.parentElement?.querySelector<HTMLImageElement>(
            ".frame--image img",
        );
    if (!image) return;

    if (image.naturalWidth === 0) {
        image.addEventListener("load", drawBalloons, { once: true });
        return;
    }

    const photo = imageBox(image, layer);
    const area = {
        x1: 0,
        y1: 0,
        x2: layer.clientWidth,
        y2: layer.clientHeight,
    };
    const placedFaces = faces.map((face) => ({
        id: face.id,
        x1: photo.x1 + face.x1 * (photo.x2 - photo.x1),
        y1: photo.y1 + face.y1 * (photo.y2 - photo.y1),
        x2: photo.x1 + face.x2 * (photo.x2 - photo.x1),
        y2: photo.y1 + face.y2 * (photo.y2 - photo.y1),
    }));

    const blocked = [...placedFaces.map(head), ...overlays(layer)];
    const svg = svgElement("svg", { "aria-hidden": "true" });

    people.forEach((person, index) => {
        const face = placedFaces
            .filter((f) => f.id === person.id && isVisible(f, area))
            .sort((a, b) => size(b) - size(a))[0];
        if (!face) return;

        const others = placedFaces.filter((f) => f !== face).map(head);
        const balloon = findSpot(face, area, blocked, others);
        if (!balloon) return;

        blocked.push(...balloonBoxes(balloon));
        svg.append(draw(balloon, person.name, COLOURS[index % COLOURS.length]));
    });

    layer.append(svg);
}

/**
 * Returns where the whole image is within the layer, including any part that
 * image_fit crops off.
 */
function imageBox(image: HTMLImageElement, layer: HTMLElement): Box {
    // Both move together during a transition, so the difference stays right.
    const layerRect = layer.getBoundingClientRect();
    const rect = image.getBoundingClientRect();
    const style = getComputedStyle(image);

    let width = rect.width;
    let height = rect.height;

    if (style.objectFit === "cover" || style.objectFit === "contain") {
        const scaleX = rect.width / image.naturalWidth;
        const scaleY = rect.height / image.naturalHeight;
        const scale =
            style.objectFit === "cover"
                ? Math.max(scaleX, scaleY)
                : Math.min(scaleX, scaleY);
        width = image.naturalWidth * scale;
        height = image.naturalHeight * scale;
    }

    // Kiosk only sets object-position as percentages.
    const [left = 50, top = 50] = style.objectPosition
        .split(" ")
        .map((value) => Number.parseFloat(value));
    const x1 = rect.left - layerRect.left + ((rect.width - width) * left) / 100;
    const y1 = rect.top - layerRect.top + ((rect.height - height) * top) / 100;

    return { x1, y1, x2: x1 + width, y2: y1 + height };
}

/** Returns the parts of the layer covered by the banner, clock and details. */
function overlays(layer: HTMLElement): Box[] {
    const toBox = (rect: DOMRect, origin: Point): Box => ({
        x1: rect.left - origin.x,
        y1: rect.top - origin.y,
        x2: rect.right - origin.x,
        y2: rect.bottom - origin.y,
    });

    // The details move with the photo, but the rest of the screen stays still,
    // so a photo that is sliding in is measured by where it will end up.
    const layerRect = layer.getBoundingClientRect();
    const moving = { x: layerRect.left, y: layerRect.top };
    const still = restingPosition(layer);

    const boxes: Box[] = [];
    const add = (rect: DOMRect | null | undefined, origin: Point) => {
        if (rect && rect.width > 0 && rect.height > 0)
            boxes.push(toBox(rect, origin));
    };

    add(contentRect(document.getElementById("clock")), still);
    add(contentRect(document.getElementById("weather-container")), still);
    for (const selector of [
        ".birthday--pill",
        ".birthday--hat",
        ".birthday--bunting",
    ])
        add(document.querySelector(selector)?.getBoundingClientRect(), still);
    for (const selector of [".asset--metadata", ".asset-metadata-qr"])
        add(
            contentRect(layer.parentElement?.querySelector(selector) ?? null),
            moving,
        );

    return boxes;
}

/** Returns an element's position on screen, ignoring transforms. */
function restingPosition(element: HTMLElement): Point {
    const position = { x: 0, y: 0 };
    for (
        let current: Element | null = element;
        current instanceof HTMLElement;
        current = current.offsetParent
    ) {
        position.x +=
            current.offsetLeft + (current === element ? 0 : current.clientLeft);
        position.y +=
            current.offsetTop + (current === element ? 0 : current.clientTop);
    }
    return position;
}

/** Tries a full-size balloon in each spot, then a smaller one without a name. */
function findSpot(
    face: Box,
    area: Box,
    blocked: Box[],
    others: Box[],
): Balloon | null {
    const shortSide = Math.min(area.x2, area.y2);
    const radius = Math.min(
        Math.max((face.y2 - face.y1) * 0.55, shortSide * 0.06),
        shortSide * 0.12,
    );

    for (const small of [false, true]) {
        for (const spot of SPOTS) {
            const balloon = balloonAt(
                face,
                spot,
                small ? radius * SMALL_BALLOON : radius,
                small,
            );
            if (
                fits(balloon, area, blocked) &&
                pointsAt(balloon, head(face), others)
            )
                return balloon;
        }
    }

    return null;
}

function balloonAt(
    face: Box,
    { side, drop, level }: (typeof SPOTS)[number],
    radius: number,
    small: boolean,
): Balloon {
    const space = radius * 0.2;
    const top = head(face);
    const end =
        side === 0
            ? { x: (top.x1 + top.x2) / 2, y: top.y1 - space }
            : {
                  x: side > 0 ? top.x2 + space : top.x1 - space,
                  y: level
                      ? (face.y1 + face.y2) / 2 + radius * (STRETCH + 1.1)
                      : face.y1 + (face.y2 - face.y1) * drop,
              };
    const centre = {
        x: end.x + side * radius * 1.1,
        y: end.y - radius * (STRETCH + 1.1),
    };
    const start = { x: centre.x, y: centre.y + radius * STRETCH };
    const bend = {
        x: start.x + radius * (side === 0 ? 0.35 : side * 0.3),
        y: (start.y + end.y) / 2 + radius * 0.2,
    };

    return { centre, radius, string: [start, bend, end], small };
}

/** Returns the face with room for the hair and ears, which Immich leaves out. */
function head(face: Box): Box {
    const width = face.x2 - face.x1;
    const height = face.y2 - face.y1;
    return {
        x1: face.x1 - width * 0.15,
        y1: face.y1 - height * 0.3,
        x2: face.x2 + width * 0.15,
        y2: face.y2,
    };
}

function size(box: Box): number {
    return (box.x2 - box.x1) * (box.y2 - box.y1);
}

/** Returns whether at least half of the face is on screen. */
function isVisible(face: Box, area: Box): boolean {
    const visible = {
        x1: Math.max(face.x1, area.x1),
        y1: Math.max(face.y1, area.y1),
        x2: Math.min(face.x2, area.x2),
        y2: Math.min(face.y2, area.y2),
    };
    return (
        visible.x2 > visible.x1 &&
        visible.y2 > visible.y1 &&
        size(visible) >= size(face) / 2
    );
}

function fits(balloon: Balloon, area: Box, blocked: Box[]): boolean {
    const margin = balloon.radius * 0.1;
    return balloonBoxes(balloon).every(
        (box) =>
            box.x1 >= area.x1 + margin &&
            box.y1 >= area.y1 + margin &&
            box.x2 <= area.x2 - margin &&
            box.y2 <= area.y2 - margin &&
            !blocked.some((other) => overlaps(box, other)),
    );
}

/** Returns whether the string clearly ends at this head and not another. */
function pointsAt(balloon: Balloon, own: Box, others: Box[]): boolean {
    const end = balloon.string[2];
    const ownDistance = distance(end, own);
    return others.every(
        (other) => distance(end, other) >= ownDistance + balloon.radius * 0.3,
    );
}

function distance(point: Point, box: Box): number {
    return Math.hypot(
        Math.max(box.x1 - point.x, 0, point.x - box.x2),
        Math.max(box.y1 - point.y, 0, point.y - box.y2),
    );
}

function overlaps(a: Box, b: Box): boolean {
    return a.x1 < b.x2 && a.x2 > b.x1 && a.y1 < b.y2 && a.y2 > b.y1;
}

/** Returns boxes that together cover the balloon and its string. */
function balloonBoxes({ centre, radius, string }: Balloon): Box[] {
    const boxes = [
        {
            x1: centre.x - radius,
            y1: centre.y - radius * STRETCH,
            x2: centre.x + radius,
            y2: centre.y + radius * STRETCH,
        },
    ];

    const steps = 8;
    for (let i = 0; i < steps; i++) {
        const a = alongString(string, i / steps);
        const b = alongString(string, (i + 1) / steps);
        boxes.push({
            x1: Math.min(a.x, b.x) - 1,
            y1: Math.min(a.y, b.y),
            x2: Math.max(a.x, b.x) + 1,
            y2: Math.max(a.y, b.y),
        });
    }

    return boxes;
}

function alongString([start, bend, end]: Balloon["string"], t: number): Point {
    const at = (a: number, b: number, c: number) =>
        (1 - t) ** 2 * a + 2 * (1 - t) * t * b + t ** 2 * c;
    return { x: at(start.x, bend.x, end.x), y: at(start.y, bend.y, end.y) };
}

function draw(balloon: Balloon, name: string, colour: string): SVGGElement {
    const { centre, radius, string } = balloon;
    const [start, bend, end] = string;
    const knot = radius * 0.17;
    const group = svgElement("g", { class: "birthday--balloon" });

    group.append(
        svgElement("path", {
            d: `M${start.x} ${start.y}Q${bend.x} ${bend.y} ${end.x} ${end.y}`,
            fill: "none",
            stroke: "#fff",
            "stroke-width": Math.max(radius * 0.05, 1.5),
            "stroke-linecap": "round",
        }),
        svgElement("path", {
            d: `M${start.x - knot} ${start.y + knot}L${start.x} ${start.y - knot}L${start.x + knot} ${start.y + knot}Z`,
            fill: colour,
        }),
        svgElement("ellipse", {
            cx: centre.x,
            cy: centre.y,
            rx: radius,
            ry: radius * STRETCH,
            fill: colour,
        }),
        svgElement("ellipse", {
            cx: centre.x - radius * 0.38,
            cy: centre.y - radius * 0.62,
            rx: radius * 0.14,
            ry: radius * 0.22,
            fill: "#fff",
            opacity: 0.55,
        }),
    );

    const label = nameLabel(balloon, name);
    if (label) group.append(label);

    return group;
}

/** Returns the name on one or two lines, or null if it would be too small. */
function nameLabel(
    { centre, radius, small }: Balloon,
    name: string,
): SVGTextElement | null {
    const words = name.trim().split(/\s+/);
    const options = [[words.join(" ")]];
    for (let i = 1; i < words.length; i++)
        options.push([words.slice(0, i).join(" "), words.slice(i).join(" ")]);

    let best: { lines: string[]; fontSize: number } | null = null;
    for (const lines of options) {
        const width = Math.max(...lines.map(textWidth));
        const fontSize = Math.min(
            radius * 0.5,
            (radius * NAME_WIDTH) / Math.max(width, 0.01),
        );
        if (!best || fontSize > best.fontSize) best = { lines, fontSize };
    }

    const rem = Number.parseFloat(
        getComputedStyle(document.documentElement).fontSize,
    );
    let smallest = Math.max(rem * 0.5, 11);
    if (small) {
        // As big as the people and date at the bottom of the photo would be
        // at the default font_size of 100%.
        const details = document.querySelector(".asset--metadata");
        const detailsSize = details
            ? Number.parseFloat(getComputedStyle(details).fontSize)
            : rem;
        smallest = Math.max(smallest, ((detailsSize || rem) * 16) / rem);
    }
    if (!best || best.fontSize < smallest) return null;

    const { lines, fontSize } = best;
    const text = svgElement("text", {
        "font-size": fontSize,
        "text-anchor": "middle",
    });
    lines.forEach((line, i) => {
        const tspan = svgElement("tspan", {
            x: centre.x,
            y: centre.y + fontSize * (0.4 + 1.1 * (i - (lines.length - 1) / 2)),
        });
        tspan.textContent = line;
        text.append(tspan);
    });

    return text;
}

let measureContext: CanvasRenderingContext2D | null = null;

/** Returns the width of text at a font size of 1. */
function textWidth(text: string): number {
    measureContext ??= document.createElement("canvas").getContext("2d");
    if (!measureContext) return Number.POSITIVE_INFINITY;

    measureContext.font = `bold 100px ${getComputedStyle(document.body).fontFamily}`;
    return measureContext.measureText(text).width / 100;
}

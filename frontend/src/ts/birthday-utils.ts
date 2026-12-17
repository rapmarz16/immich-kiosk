const SVG_NAMESPACE = "http://www.w3.org/2000/svg";

/** Creates an SVG element with the given attributes. */
export function svgElement<K extends keyof SVGElementTagNameMap>(
    name: K,
    attributes: Record<string, string | number>,
): SVGElementTagNameMap[K] {
    const element = document.createElementNS(SVG_NAMESPACE, name);
    for (const [key, value] of Object.entries(attributes))
        element.setAttribute(key, `${value}`);
    return element;
}

export function svgPath(d: string): SVGPathElement {
    return svgElement("path", { d });
}

/** Returns the area an element's content covers, or null if it has none. */
export function contentRect(element: Element | null): DOMRect | null {
    if (!element) return null;

    const range = document.createRange();
    range.selectNodeContents(element);

    const rect = range.getBoundingClientRect();
    return rect.width > 0 && rect.height > 0 ? rect : null;
}

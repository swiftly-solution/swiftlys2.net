const RESERVED_NAMES = new Set(["SchemaClass", "SchemaField", "SchemaFixedArray", "SchemaFixedString"]);

export function toInterfaceName(className: string): string {
    if (RESERVED_NAMES.has(className)) return `I${className}`;
    return className.replaceAll(":", "_");
}

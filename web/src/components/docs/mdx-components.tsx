import { useDocData } from "@/components/docs/doc-context";
import type { ComponentProps } from "react";
import { Callout } from "@/components/docs/callout";
import { Box } from "@/components/docs/box";
import { Download } from "@/components/docs/download";
import { Tabs, Tab } from "@/components/docs/tabs";
import { Steps, Step } from "@/components/docs/steps";
import { ColorPicker } from "@/components/docs/color-picker";
import { Heading } from "@/components/docs/heading";
import {
    ApiRef,
    ConvarRef,
    EntityRef,
    GameEventRef,
    ProtobufRef,
    SchemaRef,
} from "@/components/docs/refs";

const PRE_CLASS =
    "my-4 overflow-x-auto rounded-xl border border-white/10 bg-zinc-950 p-4 font-mono text-sm [&>code]:bg-transparent [&>code]:p-0 [&>code]:text-inherit";

function CodeBlock({ index }: { index: number }) {
    const { codeBlocks } = useDocData();
    return (
        <pre className={PRE_CLASS}>
            <code dangerouslySetInnerHTML={{ __html: codeBlocks[index] ?? "" }} />
        </pre>
    );
}

export const mdxComponents = {
    CodeBlock,
    Callout,
    Box,
    Download,
    Tabs,
    Tab,
    Steps,
    Step,
    ColorPicker,
    SchemaRef,
    EntityRef,
    ProtobufRef,
    GameEventRef,
    ConvarRef,
    ApiRef,
    h1: (props: ComponentProps<"h1">) => <Heading as="h1" {...props} />,
    h2: (props: ComponentProps<"h2">) => <Heading as="h2" {...props} />,
    h3: (props: ComponentProps<"h3">) => <Heading as="h3" {...props} />,
    h4: (props: ComponentProps<"h4">) => <Heading as="h4" {...props} />,
    p: (props: ComponentProps<"p">) => (
        <p className="my-3 leading-relaxed text-zinc-400" {...props} />
    ),
    a: (props: ComponentProps<"a">) => (
        <a className="text-accent hover:underline" {...props} />
    ),
    ul: (props: ComponentProps<"ul">) => (
        <ul
            className="my-3 list-disc space-y-1 pl-6 text-zinc-400"
            {...props}
        />
    ),
    ol: (props: ComponentProps<"ol">) => (
        <ol
            className="my-3 list-decimal space-y-1 pl-6 text-zinc-400"
            {...props}
        />
    ),
    li: (props: ComponentProps<"li">) => <li {...props} />,
    code: (props: ComponentProps<"code">) => (
        <code
            className="rounded bg-black/40 px-1.5 py-0.5 font-mono text-[0.85em] text-accent"
            {...props}
        />
    ),
    pre: (props: ComponentProps<"pre">) => (
        <pre
            className="my-4 overflow-x-auto rounded-xl border border-white/10 bg-zinc-950 p-4 font-mono text-sm text-zinc-300 [&>code]:bg-transparent [&>code]:p-0 [&>code]:text-inherit"
            {...props}
        />
    ),
    figure: (props: ComponentProps<"figure">) => (
        <figure className="my-4" {...props} />
    ),
    figcaption: (props: ComponentProps<"figcaption">) => (
        <figcaption
            className="rounded-t-xl border border-b-0 border-white/10 bg-zinc-900 px-4 py-2 font-mono text-xs text-zinc-400 [&+pre]:mt-0 [&+pre]:rounded-t-none"
            {...props}
        />
    ),
    strong: (props: ComponentProps<"strong">) => (
        <strong className="font-semibold text-white" {...props} />
    ),
    hr: () => <hr className="my-8 border-white/10" />,
    table: (props: ComponentProps<"table">) => (
        <div className="my-4 overflow-x-auto rounded-xl border border-white/10 bg-zinc-950 font-mono text-sm">
            <table className="w-full border-collapse text-left" {...props} />
        </div>
    ),
    thead: (props: ComponentProps<"thead">) => (
        <thead className="border-b border-white/10" {...props} />
    ),
    tbody: (props: ComponentProps<"tbody">) => (
        <tbody className="divide-y divide-white/5" {...props} />
    ),
    tr: (props: ComponentProps<"tr">) => (
        <tr className="transition-colors hover:bg-white/[0.03]" {...props} />
    ),
    th: (props: ComponentProps<"th">) => (
        <th
            className="whitespace-nowrap px-4 py-2 text-xs uppercase tracking-wide text-zinc-500"
            {...props}
        />
    ),
    td: (props: ComponentProps<"td">) => (
        <td className="px-4 py-2 text-zinc-300" {...props} />
    ),
};

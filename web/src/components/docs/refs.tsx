import Link from "@/components/link";
import { AlertTriangle } from "lucide-react";
import type { DocRef } from "@/lib/sdk";
import { refKey, useDocData } from "@/components/docs/doc-context";

const REF_CLASS =
    "not-prose mx-0.5 inline-flex translate-y-[0.15em] items-center gap-1.5 rounded-md border border-white/10 bg-black/30 px-1.5 py-0.5 align-baseline font-mono text-[0.85em] text-zinc-200 no-underline transition-colors hover:border-accent/40 hover:text-accent";

function RefLink({ kind, docRef }: { kind: string; docRef: DocRef }) {
    return (
        <Link href={docRef.href} className={REF_CLASS}>
            <span className="text-[0.75em] uppercase tracking-wide text-zinc-500">{kind}</span>
            {docRef.label}
        </Link>
    );
}

function BrokenRef({ kind, name }: { kind: string; name: string }) {
    return (
        <span
            title={`${kind} "${name}" not found`}
            className="not-prose mx-0.5 inline-flex translate-y-[0.15em] items-center gap-1.5 rounded-md border border-dashed border-rose-500/40 bg-rose-500/5 px-1.5 py-0.5 align-baseline font-mono text-[0.85em] text-rose-400"
        >
            <AlertTriangle className="h-3 w-3 shrink-0" />
            {name}
        </span>
    );
}

function Ref({
    kind,
    label,
    name,
    member,
    game,
}: {
    kind: string;
    label: string;
    name: string;
    member?: string;
    game?: string;
}) {
    const { refs } = useDocData();
    const docRef = refs[refKey(kind, name, member, game)];
    const shown = member ? `${name}.${member}` : name;
    return docRef ? (
        <RefLink kind={label} docRef={docRef} />
    ) : (
        <BrokenRef kind={label} name={shown} />
    );
}

type Props = { name: string; game?: string };

export const SchemaRef = (p: Props) => <Ref kind="schema" label="Schema" {...p} />;
export const EntityRef = (p: Props) => <Ref kind="entity" label="Entity" {...p} />;
export const ProtobufRef = (p: Props) => <Ref kind="protobuf" label="Protobuf" {...p} />;
export const GameEventRef = (p: Props) => <Ref kind="gameevent" label="Event" {...p} />;
export const ConvarRef = (p: Props) => <Ref kind="convar" label="ConVar" {...p} />;
export const ApiRef = (p: { name: string; member?: string }) => <Ref kind="api" label="API" {...p} />;

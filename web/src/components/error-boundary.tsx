import { Component, type ReactNode } from "react";

type Props = { fallback: ReactNode; children: ReactNode; resetKey?: unknown };

export class ErrorBoundary extends Component<Props, { failed: boolean }> {
    state = { failed: false };

    static getDerivedStateFromError() {
        return { failed: true };
    }

    componentDidUpdate(prev: Props) {
        if (this.state.failed && prev.resetKey !== this.props.resetKey) {
            this.setState({ failed: false });
        }
    }

    render() {
        return this.state.failed ? this.props.fallback : this.props.children;
    }
}

export function Unavailable({ children }: { children: ReactNode }) {
    return (
        <div className="rounded-2xl border border-white/10 bg-zinc-950/40 p-6 text-center text-sm text-zinc-500">
            {children}
        </div>
    );
}

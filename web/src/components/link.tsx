import type { ComponentProps } from "react";
import { Link as RouterLink } from "react-router";

type LinkProps = Omit<ComponentProps<"a">, "href"> & {
    href: string;
    replace?: boolean;
};

export default function Link({ href, replace, ...rest }: LinkProps) {
    if (/^[a-z][a-z\d+.-]*:/i.test(href) || href.startsWith("#")) {
        return <a href={href} {...rest} />;
    }
    return <RouterLink to={href} replace={replace} {...rest} />;
}

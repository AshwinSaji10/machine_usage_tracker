import type { ComponentPropsWithoutRef } from "react";

export function WorkCard({ className, ...props }: ComponentPropsWithoutRef<"section">) {
    return <section className={className ? "work-card " + className : "work-card"} {...props} />;
}

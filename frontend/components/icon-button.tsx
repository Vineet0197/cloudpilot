import type { ButtonHTMLAttributes, ReactNode } from "react";

interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  icon: ReactNode;
  children: ReactNode;
  variant?: "primary" | "secondary" | "danger";
}

export function IconButton({ icon, children, variant = "secondary", className = "", ...props }: IconButtonProps) {
  return (
    <button className={`button button-${variant} ${className}`} {...props}>
      <span className="button-icon">{icon}</span>
      <span>{children}</span>
    </button>
  );
}

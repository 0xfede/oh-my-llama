import { forwardRef } from "react";
import { Menu, MenuButton, MenuItem, MenuItems } from "@headlessui/react";
import {
  CheckIcon,
  ChevronDownIcon,
  LightBulbIcon,
} from "@heroicons/react/24/outline";
import type { ThinkingValue } from "@/api";

function label(value: ThinkingValue) {
  if (typeof value === "boolean") return value ? "On" : "Off";
  if (value === "xhigh") return "Extra high";
  return value.charAt(0).toUpperCase() + value.slice(1);
}

interface ThinkButtonProps {
  values: ThinkingValue[];
  value: ThinkingValue;
  onChange: (value: ThinkingValue) => void;
  disabled?: boolean;
}

export const ThinkButton = forwardRef<HTMLButtonElement, ThinkButtonProps>(
  function ThinkButton({ values, value, onChange, disabled }, ref) {
    const name = values.some((choice) => typeof choice === "string")
      ? "Reasoning effort"
      : "Thinking";
    return (
      <Menu>
        <MenuButton
          ref={ref}
          disabled={disabled}
          aria-label={`${name}, ${label(value)}`}
          title={name}
          className="flex h-9 items-center gap-1.5 whitespace-nowrap rounded-full bg-white px-2.5 text-sm text-neutral-700 focus-visible:outline-2 focus-visible:outline-blue-500 enabled:cursor-pointer disabled:opacity-50 dark:bg-neutral-700 dark:text-neutral-200"
        >
          <LightBulbIcon className="size-4 shrink-0" />
          {label(value)}
          <ChevronDownIcon className="size-3 shrink-0 text-neutral-500 dark:text-neutral-400" />
        </MenuButton>
        <MenuItems
          aria-label={name}
          anchor={{ to: "top end", gap: 8 }}
          modal={false}
          className="z-50 min-w-32 rounded-xl border border-neutral-200 bg-white p-1 text-sm text-neutral-800 shadow-lg focus:outline-none dark:border-neutral-700 dark:bg-neutral-800 dark:text-neutral-100"
        >
          {values.map((choice) => (
            <MenuItem
              key={`${typeof choice}:${choice}`}
              as="button"
              type="button"
              aria-current={choice === value ? "true" : undefined}
              onClick={() => onChange(choice)}
              className="flex w-full cursor-pointer items-center justify-between gap-3 rounded-lg px-2.5 py-1.5 data-focus:bg-neutral-100 dark:data-focus:bg-neutral-700"
            >
              {label(choice)}
              {choice === value && <CheckIcon className="size-4" />}
            </MenuItem>
          ))}
        </MenuItems>
      </Menu>
    );
  },
);

"use client";

import { ListBox, Select } from "@heroui/react";

/** Compact single-select over [value, label] pairs. */
export function MiniSelect<T extends string>({
  label,
  value,
  options,
  onChange,
  className = "w-36",
}: {
  label: string;
  value: T;
  options: readonly (readonly [T, string])[];
  onChange: (v: T) => void;
  className?: string;
}) {
  return (
    <Select aria-label={label} className={className} value={value} onChange={(k) => k != null && onChange(k as T)}>
      <Select.Trigger>
        <Select.Value />
        <Select.Indicator />
      </Select.Trigger>
      <Select.Popover>
        <ListBox>
          {options.map(([v, text]) => (
            <ListBox.Item key={v} id={v} textValue={text}>
              {text}
              <ListBox.ItemIndicator />
            </ListBox.Item>
          ))}
        </ListBox>
      </Select.Popover>
    </Select>
  );
}

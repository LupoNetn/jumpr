type IconProps = { className?: string };

export function GithubIcon({ className = "h-5 w-5" }: IconProps) {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" fill="currentColor" className={className}>
      <path d="M12 .5C5.65.5.5 5.65.5 12c0 5.08 3.29 9.39 7.86 10.91.58.11.79-.25.79-.55v-2.15c-3.2.7-3.87-1.36-3.87-1.36-.52-1.33-1.28-1.68-1.28-1.68-1.04-.71.08-.7.08-.7 1.15.08 1.76 1.19 1.76 1.19 1.03 1.76 2.69 1.25 3.35.96.1-.75.4-1.25.72-1.54-2.55-.29-5.23-1.28-5.23-5.68 0-1.26.45-2.28 1.19-3.09-.12-.29-.52-1.46.11-3.05 0 0 .97-.31 3.18 1.18a11.1 11.1 0 0 1 5.8 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.76.12 3.05.74.81 1.18 1.83 1.18 3.09 0 4.41-2.69 5.38-5.25 1.28.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.55A11.51 11.51 0 0 0 23.5 12C23.5 5.65 18.35.5 12 .5Z" />
    </svg>
  );
}

export function ArrowIcon({ className = "h-4 w-4" }: IconProps) {
  return (
    <svg aria-hidden="true" viewBox="0 0 20 20" fill="none" className={className}>
      <path d="M4 10h11M11 5l5 5-5 5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function ArrowUpRightIcon({ className = "h-4 w-4" }: IconProps) {
  return (
    <svg aria-hidden="true" viewBox="0 0 20 20" fill="none" className={className}>
      <path d="M5 15 15 5M7 5h8v8" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function CheckIcon({ className = "h-4 w-4" }: IconProps) {
  return (
    <svg aria-hidden="true" viewBox="0 0 20 20" fill="none" className={className}>
      <path d="m4 10.5 3.4 3.4L16 5.8" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

export function LockIcon({ className = "h-5 w-5" }: IconProps) {
  return (
    <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}>
      <rect x="5" y="10" width="14" height="10" rx="2.5" stroke="currentColor" strokeWidth="1.8" />
      <path d="M8.5 10V7.5a3.5 3.5 0 0 1 7 0V10M12 14v2.5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" />
    </svg>
  );
}

export function GridIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><rect x="3" y="3" width="7" height="7" rx="1.5" stroke="currentColor" strokeWidth="1.8"/><rect x="14" y="3" width="7" height="7" rx="1.5" stroke="currentColor" strokeWidth="1.8"/><rect x="3" y="14" width="7" height="7" rx="1.5" stroke="currentColor" strokeWidth="1.8"/><rect x="14" y="14" width="7" height="7" rx="1.5" stroke="currentColor" strokeWidth="1.8"/></svg>;
}
export function RepoIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M5 3.5h13.5v17H5z" stroke="currentColor" strokeWidth="1.8"/><path d="M5 17.5h13.5M8.5 7h6" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/></svg>;
}
export function FolderIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M3 6.5A1.5 1.5 0 0 1 4.5 5h5l2 2.5h8A1.5 1.5 0 0 1 21 9v8.5a1.5 1.5 0 0 1-1.5 1.5h-15A1.5 1.5 0 0 1 3 17.5z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round"/></svg>;
}
export function RefreshIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M20 12a8 8 0 1 1-2.34-5.66M20 3v5h-5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"/></svg>;
}
export function SearchIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><circle cx="11" cy="11" r="6.5" stroke="currentColor" strokeWidth="1.8"/><path d="m16 16 5 5" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/></svg>;
}

export function MenuIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M4 7h16M4 12h16M4 17h16" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/></svg>;
}
export function CloseIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="m6 6 12 12M18 6 6 18" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/></svg>;
}
export function RocketIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M12 15c5-3.5 7-8.5 7-12-3.5 0-8.5 2-12 7l-2.5 6L12 15Z" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round"/><circle cx="14.5" cy="9.5" r="1.8" stroke="currentColor" strokeWidth="1.8"/><path d="M5 15c-1.5.5-2.5 2-2.5 4.5C5 19.5 6.5 18.5 7 17" stroke="currentColor" strokeWidth="1.8" strokeLinejoin="round"/></svg>;
}
export function GlobeIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><circle cx="12" cy="12" r="8.5" stroke="currentColor" strokeWidth="1.8"/><path d="M3.5 12h17M12 3.5c2.3 2.3 3.4 5.2 3.4 8.5s-1.1 6.2-3.4 8.5c-2.3-2.3-3.4-5.2-3.4-8.5S9.7 5.8 12 3.5Z" stroke="currentColor" strokeWidth="1.8"/></svg>;
}
export function LogsIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M8 6h12M8 12h12M8 18h12" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/><path d="M4 6h.01M4 12h.01M4 18h.01" stroke="currentColor" strokeWidth="2.6" strokeLinecap="round"/></svg>;
}
export function SettingsIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><circle cx="12" cy="12" r="3.2" stroke="currentColor" strokeWidth="1.8"/><path d="M12 2.8v3M12 18.2v3M2.8 12h3M18.2 12h3M5.5 5.5l2.1 2.1M16.4 16.4l2.1 2.1M18.5 5.5l-2.1 2.1M7.6 16.4l-2.1 2.1" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/></svg>;
}
export function PlusIcon({ className = "h-4 w-4" }: IconProps) {
  return <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" className={className}><path d="M12 5v14M5 12h14" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round"/></svg>;
}

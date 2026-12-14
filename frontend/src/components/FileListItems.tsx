import React from 'react';
import { X } from 'lucide-react';

interface FileItemProps {
  filePath: string;
  fileName: string | undefined;
  idx: number;
  isSelected: boolean;
  statusBadge: React.ReactNode;
  thumbnail: React.ReactNode;
  onSelect: (filePath: string, idx: number, e: React.MouseEvent) => void;
  onRemove: (filePath: string) => void;
}

export const FileGridItem: React.FC<FileItemProps> = ({
  filePath,
  fileName,
  idx,
  isSelected,
  statusBadge,
  thumbnail,
  onSelect,
  onRemove,
}) => (
  <div
    data-file-item="true"
    role="button"
    tabIndex={0}
    onClick={(e) => onSelect(filePath, idx, e)}
    onKeyDown={(e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        onSelect(filePath, idx, e as unknown as React.MouseEvent);
      }
    }}
    className={`p-1.5 rounded-md border flex flex-col justify-between cursor-pointer transition-colors ${
      isSelected
        ? 'bg-primary/15 border-primary ring-1 ring-primary shadow-xs'
        : 'bg-card border-border hover:bg-muted/50'
    }`}
  >
    <div className="h-28 w-full bg-background rounded-md mb-1.5 overflow-hidden border border-border relative group">
      {thumbnail}
      <span className="absolute top-1 left-1 px-1.5 py-0.5 text-[9px] font-mono font-bold bg-card/90 border border-border rounded text-foreground shadow-xs">
        #{idx + 1}
      </span>
    </div>

    <p className="text-[11px] font-semibold text-foreground truncate mb-1.5 px-0.5" title={fileName}>
      {fileName}
    </p>
    <div className="flex items-center justify-between gap-1 pt-1 border-t border-border/50">
      {statusBadge}
      <button
        onClick={(e) => {
          e.stopPropagation();
          onRemove(filePath);
        }}
        className="p-1 rounded-md bg-muted border border-border/80 text-muted-foreground hover:bg-red-600 hover:text-white hover:border-red-600 transition-colors shadow-xs"
        title="Remove file"
      >
        <X className="w-3 h-3" />
      </button>
    </div>
  </div>
);

export const FileListItem: React.FC<FileItemProps> = ({
  filePath,
  fileName,
  idx,
  isSelected,
  statusBadge,
  thumbnail,
  onSelect,
  onRemove,
}) => (
  <div
    data-file-item="true"
    role="button"
    tabIndex={0}
    onClick={(e) => onSelect(filePath, idx, e)}
    onKeyDown={(e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        onSelect(filePath, idx, e as unknown as React.MouseEvent);
      }
    }}
    className={`p-2 rounded-md flex items-center justify-between cursor-pointer border transition-colors ${
      isSelected
        ? 'bg-primary/15 border-primary ring-1 ring-primary shadow-xs'
        : 'bg-card border-border hover:bg-muted/50'
    }`}
  >
    <div className="flex items-center gap-2 min-w-0 flex-1 pr-2">
      <span className="text-[10px] font-mono text-muted-foreground w-4 text-right flex-shrink-0 font-semibold">
        {idx + 1}
      </span>
      <div className="w-7 h-7 rounded border border-border overflow-hidden flex-shrink-0 bg-background">
        {thumbnail}
      </div>
      <div className="min-w-0 flex-1">
        <p className={`text-xs truncate ${isSelected ? 'font-bold text-foreground' : 'font-medium text-foreground'}`}>
          {fileName}
        </p>
      </div>
    </div>

    <div className="flex items-center gap-1.5 flex-shrink-0">
      {statusBadge}
      <button
        onClick={(e) => {
          e.stopPropagation();
          onRemove(filePath);
        }}
        className="p-1 rounded-md bg-muted border border-border/80 text-muted-foreground hover:bg-red-600 hover:text-white hover:border-red-600 transition-colors shadow-xs"
        title="Remove file"
      >
        <X className="w-3.5 h-3.5" />
      </button>
    </div>
  </div>
);

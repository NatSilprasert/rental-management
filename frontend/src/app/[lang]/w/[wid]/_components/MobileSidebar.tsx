"use client";

import { Dialog } from "@base-ui/react/dialog";
import { MenuIcon } from "lucide-react";
import { useLayoutEffect, useState } from "react";
import { Button } from "@/components/ui/button";
import { useI18n } from "@/i18n/I18nProvider";
import { Sidebar } from "./Sidebar";

/** The sidebar as a slide-in drawer, for screens narrower than `lg`. */
export function MobileSidebar() {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);

  // Next keeps visited pages mounted but hidden; close so it isn't open on return.
  useLayoutEffect(() => () => setOpen(false), []);

  return (
    <Dialog.Root open={open} onOpenChange={setOpen}>
      <Dialog.Trigger render={<Button variant="ghost" size="icon-sm" aria-label={t.nav.openMenu} />}>
        <MenuIcon className="size-4.5" />
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Backdrop className="fixed inset-0 z-50 bg-black/30 duration-200 data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0" />
        <Dialog.Popup className="fixed inset-y-0 left-0 z-50 w-64 max-w-[85vw] bg-sidebar duration-200 outline-none data-open:animate-in data-open:slide-in-from-left data-closed:animate-out data-closed:slide-out-to-left">
          <Dialog.Title className="sr-only">{t.nav.menu}</Dialog.Title>
          <Sidebar onNavigate={() => setOpen(false)} />
        </Dialog.Popup>
      </Dialog.Portal>
    </Dialog.Root>
  );
}

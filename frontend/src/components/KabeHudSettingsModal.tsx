import { useEffect, useState } from "react";
import { Button, Spinner, Switch, toast } from "@heroui/react";
import { useTranslation } from "react-i18next";
import { FiMonitor } from "react-icons/fi";
import { GetKabeHUDSettings, SetKabeHUDSettings } from "bindings/github.com/liteldev/LeviLauncher/internal/app/contentservice";
import { UnifiedModal } from "@/components/UnifiedModal";
import { ModalDescription } from "@/components/ModalPrimitives";

type HudSettings = {
  show_hotbar_numbers: boolean;
  selection_style: "classic" | "vanilla";
  inventory_layout: "java" | "bedrock";
};

type Status = { settings: HudSettings; available: boolean; errorCode?: string };

const defaults: HudSettings = {
  show_hotbar_numbers: true,
  selection_style: "classic",
  inventory_layout: "java",
};

export function KabeHudSettingsModal({ isOpen, instanceName, onClose }: {
  isOpen: boolean;
  instanceName: string;
  onClose: () => void;
}) {
  const { t, i18n } = useTranslation();
  const label = (key: string, en: string, ja: string) =>
    t("kabeHud." + key, { defaultValue: i18n.language.startsWith("ja") ? ja : en });
  const [settings, setSettings] = useState<HudSettings>(defaults);
  const [original, setOriginal] = useState<HudSettings>(defaults);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [available, setAvailable] = useState(false);
  const [error, setError] = useState("");

  const errorLabel = (code: string) => {
    switch (code) {
      case "ERR_KABE_HUD_NOT_INSTALLED":
        return label("missing", "Install KabeJavaUI in this instance first.", "先にこのインスタンスへ KabeJavaUI を導入してください。");
      case "ERR_KABE_HUD_DISABLED":
        return label("disabled", "Enable KabeJavaUI first.", "先に KabeJavaUI を有効化してください。");
      case "ERR_KABE_HUD_PACK":
        return label("packError", "The KabeJavaUI resource pack is missing or invalid.", "KabeJavaUI のリソースが見つからないか、破損しています。");
      case "ERR_KABE_HUD_UNSUPPORTED_VERSION":
        return label("unsupported", "KabeJavaUI currently supports Minecraft 1.26.60.5 GDK x64 only. Disable it before launching another version.", "KabeJavaUI は現在 Minecraft 1.26.60.5 の GDK x64 のみ対象です。ほかのバージョンでは無効化してください。");
      default:
        return label("failed", "Could not read or apply HUD settings.", "HUD 設定の読み込み・適用に失敗しました。");
    }
  };

  useEffect(() => {
    if (!isOpen || !instanceName) return;
    let cancelled = false;
    setLoading(true);
    setAvailable(false);
    setError("");
    void (async () => {
      try {
        const status = JSON.parse(await GetKabeHUDSettings(instanceName)) as Status;
        if (cancelled) return;
        setSettings(status.settings);
        setOriginal(status.settings);
        setAvailable(status.available);
        setError(status.errorCode || "");
      } catch {
        if (!cancelled) setError("ERR_KABE_HUD_FILE");
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => { cancelled = true; };
  }, [isOpen, instanceName]);

  const changed = JSON.stringify(settings) !== JSON.stringify(original);
  const save = async () => {
    if (!available || !changed || saving) return;
    setSaving(true);
    setError("");
    try {
      const code = await SetKabeHUDSettings(instanceName, JSON.stringify(settings));
      if (code) { setError(code); return; }
      setOriginal(settings);
      toast.success(label("saved", "HUD settings applied.", "HUD 設定を適用しました。"));
      onClose();
    } catch {
      setError("ERR_KABE_HUD_FILE");
    } finally {
      setSaving(false);
    }
  };

  return (
    <UnifiedModal
      size="compact"
      isOpen={isOpen}
      onOpenChange={(open) => { if (!open && !saving) onClose(); }}
      title={label("title", "Java-style HUD", "Java 風 HUD")}
      type="primary"
      icon={<FiMonitor className="w-6 h-6" />}
      onConfirm={save}
      onCancel={onClose}
      showCancelButton
      confirmText={label("apply", "Apply", "適用")}
      cancelText={t("common.cancel")}
      confirmButtonProps={{ isDisabled: loading || !available || !changed, isPending: saving }}
      cancelButtonProps={{ isDisabled: saving }}
    >
      <div className="flex flex-col gap-4">
        <ModalDescription>
          {label("help", "Close Minecraft before applying. Changes take effect on the next launch.", "Minecraft を終了してから適用してください。次回起動時に反映されます。")}
        </ModalDescription>
        {loading ? <Spinner size="sm" /> : null}
        {error ? <p role="alert" className="text-sm text-danger">{errorLabel(error)}</p> : null}
        {!loading && available && <>
          {([
            ["numbers", "Hotbar numbers", "ホットバー番号", settings.show_hotbar_numbers, (v: boolean) => setSettings(s => ({ ...s, show_hotbar_numbers: v }))],
            ["selection", "Classic selection frame", "Java 風の選択枠", settings.selection_style === "classic", (v: boolean) => setSettings(s => ({ ...s, selection_style: v ? "classic" : "vanilla" }))],
            ["inventory", "Java-style crafting layout", "Java 風クラフト配置", settings.inventory_layout === "java", (v: boolean) => setSettings(s => ({ ...s, inventory_layout: v ? "java" : "bedrock" }))],
          ] as const).map(([key, en, ja, selected, update]) => (
            <div key={key} className="flex items-center justify-between gap-3">
              <span>{label(key, en, ja)}</span>
              <Switch
                aria-label={label(key, en, ja)}
                isSelected={selected}
                isDisabled={saving}
                onChange={update}
                className="group"
              >
                <Switch.Content>
                  <Switch.Control className="group-data-[selected]:bg-brand-500">
                    <Switch.Thumb />
                  </Switch.Control>
                  <span />
                </Switch.Content>
              </Switch>
            </div>
          ))}
          <Button size="sm" variant="secondary" isDisabled={saving}
            onPress={() => setSettings({ ...defaults })}>
            {label("reset", "Restore Java defaults", "Java 風の初期設定に戻す")}
          </Button>
        </>}
      </div>
    </UnifiedModal>
  );
}

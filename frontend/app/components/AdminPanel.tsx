"use client";

import { useState, type ReactNode } from "react";
import type { Messages } from "../messages";
import type { useAdminPanel } from "../hooks/useAdminPanel";

type AdminPanelProps = {
  t: Messages;
  controller: ReturnType<typeof useAdminPanel>;
};

type Section = "item" | "categories" | "sizes";

const inputClass =
  "mt-1.5 min-h-11 w-full rounded-md border border-[#cbd3ca] bg-[#fbfcf9] px-3 text-base text-[#202a27] outline-none transition focus:border-[#527d67] focus:ring-2 focus:ring-[#527d67]/15 sm:text-sm";
const primaryButtonClass =
  "min-h-11 rounded-md bg-[#315c4c] px-5 text-sm font-semibold text-white transition hover:bg-[#244738] disabled:cursor-not-allowed disabled:opacity-45";
const secondaryButtonClass =
  "min-h-11 rounded-md border border-[#cbd3ca] px-4 text-sm font-semibold text-[#45534b] transition hover:bg-[#f4f6f1]";
const addFormClass =
  "mb-5 flex flex-col gap-3 rounded-lg border border-[#e1e5df] bg-[#f8faf7] p-4 sm:flex-row sm:items-end";
const listClass = "divide-y divide-[#e8ebe6] rounded-lg border border-[#e1e5df]";

const iconPaths = {
  up: "M12 19V5m-6 6 6-6 6 6",
  down: "M12 5v14m6-6-6 6-6-6",
  edit: "M4 20h4L19 9a2.8 2.8 0 0 0-4-4L4 16v4Z",
  delete: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5m4-5v5",
};

function IconButton({ icon, label, disabled, onClick }: {
  icon: keyof typeof iconPaths;
  label: string;
  disabled: boolean;
  onClick: () => void;
}) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      disabled={disabled}
      onClick={onClick}
      className={`flex size-11 items-center justify-center rounded-md transition focus-visible:outline-2 focus-visible:outline-[#315c4c] disabled:cursor-not-allowed disabled:opacity-30 ${
        icon === "delete" ? "text-[#9b4938] hover:bg-[#fff3ef]" : "text-[#45534b] hover:bg-[#edf3eb]"
      }`}
    >
      <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={1.8} strokeLinecap="round" strokeLinejoin="round" className="size-5">
        <path d={iconPaths[icon]} />
      </svg>
    </button>
  );
}

function ReferenceRow({ depth = 0, name, children }: { depth?: number; name: string; children: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-2 py-1 pl-4 pr-2">
      <p
        className={`min-w-0 break-words text-sm ${depth ? "border-l-2 border-[#d6ded5] pl-3 text-[#59675e]" : "font-semibold text-[#293730]"}`}
        style={depth ? { marginLeft: `${depth * 0.75}rem` } : undefined}
      >
        {name}
      </p>
      <div className="flex shrink-0">{children}</div>
    </div>
  );
}

export default function AdminPanel({ t, controller }: AdminPanelProps) {
  const {
    adminPanelRef,
    nameInputRef,
    formRef,
    editingName,
    formErrors,
    filledFields,
    updateFormField,
    analyzingClothing,
    analysisPreview,
    analyzeClothingImage,
    categories,
    sizes,
    form,
    editingId,
    panelExpanded,
    setPanelExpanded,
    saving,
    newCategoryName,
    setNewCategoryName,
    newCategoryParentId,
    setNewCategoryParentId,
    newSizeName,
    setNewSizeName,
    creatingReference,
    editingReference,
    referenceName,
    setReferenceName,
    referenceParentId,
    setReferenceParentId,
    savingReferenceId,
    getCategoryPath,
    getDescendantCategoryIds,
    saveItem: onSaveItem,
    cancelItemEdit: onCancelItemEdit,
    createCategory: onCreateCategory,
    createSize: onCreateSize,
    updateCategory: onUpdateCategory,
    updateSize: onUpdateSize,
    deleteCategory: onDeleteCategory,
    deleteSize: onDeleteSize,
    moveSize: onMoveSize,
    startEditCategory: onStartEditCategory,
    startEditSize: onStartEditSize,
    cancelReferenceEdit: onCancelReferenceEdit,
  } = controller;

  const [section, setSection] = useState<Section>("item");
  // Editing an item takes over the panel until it is saved or cancelled.
  const activeSection = editingId ? "item" : section;
  const sections: { id: Section; label: string }[] = [
    { id: "item", label: t.itemTab },
    { id: "categories", label: t.categories },
    { id: "sizes", label: t.sizes },
  ];

  const fieldClass = (field: keyof typeof form) =>
    formErrors[field]
      ? "border-[#a83d2b] focus:border-[#a83d2b] focus:ring-[#a83d2b]/15"
      : filledFields.includes(field)
        ? "border-[#527d67] bg-[#edf6ee] focus:border-[#527d67] focus:ring-[#527d67]/15"
        : "border-[#cbd3ca] focus:border-[#527d67] focus:ring-[#527d67]/15";

  return (
    <section ref={adminPanelRef} className={`scroll-mt-24 mb-8 border ${editingId ? "border-[#d9b45b] border-l-4" : "border-[#d6dbd3]"} bg-white p-5 shadow-[0_8px_24px_rgba(35,53,43,0.04)] sm:p-6`}>
      <div className="flex items-start justify-between gap-3 sm:items-center">
        <div className="min-w-0">
          <h2 className="text-xl font-semibold">{editingId ? t.editClothingItem : t.manageCloset}</h2>
          <p className="mt-1 text-sm text-[#68746d]">{editingId ? editingName : t.manageClosetHint}</p>
        </div>
        <button
          type="button"
          aria-expanded={panelExpanded}
          aria-controls="admin-tools-content"
          onClick={() => {
            if (!panelExpanded) setSection("item");
            setPanelExpanded(!panelExpanded);
          }}
          className={`shrink-0 ${panelExpanded ? secondaryButtonClass : primaryButtonClass}`}
        >
          {panelExpanded ? t.close : editingId ? t.edit : t.addItem}
        </button>
      </div>

      <div id="admin-tools-content" hidden={!panelExpanded} className="mt-5">
        {editingId ? null : (
          <div className="mb-5 grid grid-cols-3 gap-1 rounded-lg bg-[#edf1ea] p-1 sm:inline-grid sm:min-w-96">
            {sections.map(({ id, label }) => (
              <button
                key={id}
                type="button"
                aria-pressed={activeSection === id}
                onClick={() => setSection(id)}
                className={`min-h-10 rounded-md px-3 text-sm font-semibold transition ${
                  activeSection === id ? "bg-white text-[#315c4c] shadow-sm" : "text-[#59675e] hover:text-[#315c4c]"
                }`}
              >
                {label}
              </button>
            ))}
          </div>
        )}

        <div hidden={activeSection !== "item"}>
        <div className="mb-5">
          <div className="flex flex-col gap-4 rounded-lg border border-[#d6dbd3] bg-[#f8faf7] p-4 sm:flex-row sm:items-center sm:justify-between">
            <div className="min-w-0">
              <p className="text-sm font-semibold text-[#34433b]">
                {t.scanClothing}
              </p>

              <p className="mt-1 text-xs leading-5 text-[#718077]">
                {t.scanClothingHint}
              </p>
            </div>

            <label className="relative inline-flex min-h-11 shrink-0 cursor-pointer items-center justify-center rounded-md border border-[#315c4c] bg-white px-5 text-sm font-semibold text-[#315c4c] transition hover:bg-[#edf3eb]">
              {analyzingClothing
                ? t.analyzingClothing
                : t.takeOrChoosePhoto}

              <input
                type="file"
                accept="image/*"
                disabled={analyzingClothing}
                className="absolute inset-0 cursor-pointer opacity-0 disabled:cursor-not-allowed"
                onChange={(event) => {
                  const file = event.target.files?.[0];

                  if (file) {
                    void analyzeClothingImage(file);
                  }

                  event.currentTarget.value = "";
                }}
              />
            </label>
          </div>

          {analysisPreview ? (
            <div className="mt-4 flex items-center gap-3">
              <img
                src={analysisPreview}
                alt=""
                className="h-20 w-20 rounded-md border border-[#d6dbd3] object-cover"
              />

              <div className="min-w-0">
                {analyzingClothing ? (
                  <>
                    <p className="text-sm font-medium text-[#34433b]">
                      {t.analyzingClothing}
                    </p>

                    <p className="mt-1 text-xs text-[#718077]">
                      {t.analyzingClothingHint}
                    </p>
                  </>
                ) : (
                  <>
                    <p className="text-sm font-medium text-[#34433b]">
                      {t.analysisComplete}
                    </p>

                    <p className="mt-1 text-xs text-[#718077]">
                      {t.analysisCompleteHint}
                    </p>
                  </>
                )}
              </div>
            </div>
          ) : null}
        </div>

        <form
          ref={formRef}
          noValidate
          onSubmit={onSaveItem}
          className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4"
        >
          <label className="text-sm font-medium text-[#45534b] lg:col-span-2">
            {t.itemName}
            <input
              ref={nameInputRef}
              maxLength={120}
              value={form.name}
              onChange={(event) => updateFormField("name", event.target.value)}
              placeholder={t.namePlaceholder}
              autoCapitalize="sentences"
              autoComplete="off"
              enterKeyHint="done"
              aria-invalid={formErrors.name ? true : undefined}
              aria-describedby={formErrors.name ? "item-name-error" : undefined}
              className={`mt-1.5 min-h-11 w-full rounded-md border bg-[#fbfcf9] px-3 text-base text-[#202a27] outline-none transition focus:ring-2 sm:text-sm ${fieldClass("name")}`}
            />
            {formErrors.name ? (
              <span id="item-name-error" role="alert" className="mt-1 block text-xs font-medium text-[#a83d2b]">{t[formErrors.name]}</span>
            ) : null}
          </label>
          <label className="text-sm font-medium text-[#45534b]">
            {t.category}
            <select
              value={form.category_id}
              onChange={(event) => updateFormField("category_id", event.target.value)}
              aria-invalid={formErrors.category_id ? true : undefined}
              className={`mt-1.5 min-h-11 w-full rounded-md border bg-[#fbfcf9] px-3 text-base text-[#202a27] outline-none transition focus:ring-2 sm:text-sm ${fieldClass("category_id")}`}
            >
              {categories.map((category) => (
                <option key={category.id} value={category.id}>{getCategoryPath(category.id)}</option>
              ))}
            </select>
            {formErrors.category_id ? (
              <span role="alert" className="mt-1 block text-xs font-medium text-[#a83d2b]">{t[formErrors.category_id]}</span>
            ) : null}
          </label>
          <label className="text-sm font-medium text-[#45534b]">
            {t.size}
            <select
              value={form.size_id}
              onChange={(event) => updateFormField("size_id", event.target.value)}
              aria-invalid={formErrors.size_id ? true : undefined}
              className={`mt-1.5 min-h-11 w-full rounded-md border bg-[#fbfcf9] px-3 text-base text-[#202a27] outline-none transition focus:ring-2 sm:text-sm ${fieldClass("size_id")}`}
            >
              {sizes.map((size) => (
                <option key={size.id} value={size.id}>{size.name}</option>
              ))}
            </select>
            {formErrors.size_id ? (
              <span role="alert" className="mt-1 block text-xs font-medium text-[#a83d2b]">{t[formErrors.size_id]}</span>
            ) : null}
          </label>
          <div
            className={`flex items-end gap-2 sm:col-span-2 lg:col-span-4 ${
              editingId
                ? "sticky bottom-[4.5rem] z-10 -mx-5 border-t border-[#e1e5df] bg-white px-5 py-3 sm:static sm:mx-0 sm:border-0 sm:p-0"
                : ""
            }`}
          >
            <button
              type="submit"
              disabled={saving}
              className="min-h-11 flex-1 rounded-md bg-[#315c4c] px-5 text-sm font-semibold text-white transition hover:bg-[#244738] disabled:cursor-not-allowed disabled:opacity-45 sm:flex-none"
            >
              {saving ? t.saving : editingId ? t.saveChanges : t.addItem}
            </button>
            {editingId ? (
              <button
                type="button"
                onClick={onCancelItemEdit}
                className="min-h-11 rounded-md border border-[#cbd3ca] px-4 text-sm font-semibold text-[#45534b] transition hover:bg-[#f4f6f1]"
              >
                {t.cancel}
              </button>
            ) : null}
          </div>
        </form>

        </div>

        <div hidden={activeSection !== "categories"}>
          <form onSubmit={onCreateCategory} className={addFormClass}>
            <label className="flex-1 text-sm font-medium text-[#45534b]">
              {t.categoryName}
              <input
                required
                maxLength={120}
                value={newCategoryName}
                onChange={(event) => setNewCategoryName(event.target.value)}
                placeholder={t.categoryPlaceholder}
                className={inputClass}
              />
            </label>
            <label className="flex-1 text-sm font-medium text-[#45534b]">
              {t.parentCategory}
              <select
                value={newCategoryParentId}
                onChange={(event) => setNewCategoryParentId(event.target.value)}
                className={inputClass}
              >
                <option value="">{t.noParentCategory}</option>
                {categories.map((category) => (
                  <option key={category.id} value={category.id}>{getCategoryPath(category.id)}</option>
                ))}
              </select>
            </label>
            <button type="submit" disabled={creatingReference !== null} className={primaryButtonClass}>
              {creatingReference === "category" ? "…" : t.addCategory}
            </button>
          </form>
          {categories.length > 0 ? (
            <ul className={listClass}>
              {categories.map((category) => {
                const path = getCategoryPath(category.id);
                return (
                  <li key={category.id}>
                    {editingReference?.kind === "category" && editingReference.id === category.id ? (
                      <form onSubmit={(event) => void onUpdateCategory(event, category)} className="flex flex-col gap-3 bg-[#f8faf7] p-4 sm:flex-row sm:items-end">
                        <label className="flex-1 text-sm font-medium text-[#45534b]">
                          {t.categoryName}
                          <input autoFocus required maxLength={120} value={referenceName} onChange={(event) => setReferenceName(event.target.value)} className={inputClass} />
                        </label>
                        <label className="flex-1 text-sm font-medium text-[#45534b]">
                          {t.parentCategory}
                          <select value={referenceParentId} onChange={(event) => setReferenceParentId(event.target.value)} className={inputClass}>
                            <option value="">{t.noParentCategory}</option>
                            {categories
                              .filter((option) => !getDescendantCategoryIds(category.id).has(option.id))
                              .map((option) => (
                                <option key={option.id} value={option.id}>{getCategoryPath(option.id)}</option>
                              ))}
                          </select>
                        </label>
                        <div className="flex gap-2">
                          <button type="submit" disabled={savingReferenceId === category.id} className={primaryButtonClass}>{t.saveChanges}</button>
                          <button type="button" onClick={onCancelReferenceEdit} className={secondaryButtonClass}>{t.cancel}</button>
                        </div>
                      </form>
                    ) : (
                      <ReferenceRow depth={path.split(" > ").length - 1} name={category.name}>
                        <IconButton icon="edit" label={`${t.edit}: ${path}`} disabled={savingReferenceId === category.id} onClick={() => onStartEditCategory(category)} />
                        <IconButton icon="delete" label={`${t.delete}: ${path}`} disabled={savingReferenceId === category.id} onClick={() => void onDeleteCategory(category)} />
                      </ReferenceRow>
                    )}
                  </li>
                );
              })}
            </ul>
          ) : null}
        </div>

        <div hidden={activeSection !== "sizes"}>
          <form onSubmit={onCreateSize} className={addFormClass}>
            <label className="flex-1 text-sm font-medium text-[#45534b]">
              {t.sizeName}
              <input required maxLength={60} value={newSizeName} onChange={(event) => setNewSizeName(event.target.value)} placeholder={t.sizePlaceholder} className={inputClass} />
            </label>
            <button type="submit" disabled={creatingReference !== null} className={primaryButtonClass}>
              {creatingReference === "size" ? "…" : t.addSize}
            </button>
          </form>
          {sizes.length > 0 ? (
            <ul className={listClass}>
              {sizes.map((size, index) => (
                <li key={size.id}>
                  {editingReference?.kind === "size" && editingReference.id === size.id ? (
                    <form onSubmit={(event) => void onUpdateSize(event, size)} className="flex flex-col gap-3 bg-[#f8faf7] p-4 sm:flex-row sm:items-end">
                      <label className="flex-1 text-sm font-medium text-[#45534b]">
                        {t.sizeName}
                        <input autoFocus required maxLength={60} value={referenceName} onChange={(event) => setReferenceName(event.target.value)} className={inputClass} />
                      </label>
                      <div className="flex gap-2">
                        <button type="submit" disabled={savingReferenceId === size.id} className={primaryButtonClass}>{t.saveChanges}</button>
                        <button type="button" onClick={onCancelReferenceEdit} className={secondaryButtonClass}>{t.cancel}</button>
                      </div>
                    </form>
                  ) : (
                    <ReferenceRow name={size.name}>
                      <IconButton icon="up" label={`${t.moveUp}: ${size.name}`} disabled={savingReferenceId !== null || index === 0} onClick={() => void onMoveSize(size, -1)} />
                      <IconButton icon="down" label={`${t.moveDown}: ${size.name}`} disabled={savingReferenceId !== null || index === sizes.length - 1} onClick={() => void onMoveSize(size, 1)} />
                      <IconButton icon="edit" label={`${t.edit}: ${size.name}`} disabled={savingReferenceId === size.id} onClick={() => onStartEditSize(size)} />
                      <IconButton icon="delete" label={`${t.delete}: ${size.name}`} disabled={savingReferenceId === size.id} onClick={() => void onDeleteSize(size)} />
                    </ReferenceRow>
                  )}
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      </div>
    </section>
  );
}

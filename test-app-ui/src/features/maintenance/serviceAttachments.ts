export type ServiceAttachment = {
    id: string;
    /** Local object URL or data URL for thumbnail preview (never uploaded by itself). */
    previewUrl: string;
    /** Blob uploaded only when Record service is submitted. */
    blob: Blob;
    name: string;
};

export function revokeAttachment(attachment: ServiceAttachment) {
    if (attachment.previewUrl.startsWith("blob:")) URL.revokeObjectURL(attachment.previewUrl);
}

export function revokeAttachments(attachments: ServiceAttachment[]) {
    attachments.forEach(revokeAttachment);
}

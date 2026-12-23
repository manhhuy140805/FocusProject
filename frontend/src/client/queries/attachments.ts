import {useMutation} from '@tanstack/vue-query'
import {
	ticketAttachmentsDelete,
	ticketAttachmentsDownload,
	ticketAttachmentsPreview,
	ticketAttachmentsUpload,
} from '@/client/generated'
import type {
	TicketAttachment,
	TicketAttachmentsPreviewData,
} from '@/client/generated'
import {i18n} from '@/i18n'
import {expectBlob} from './blobResponse'
import {contextMutationOptions} from './contextMutation'
import {
	invalidateTicketMembership,
	mapTicketEverywhere,
} from './ticketCache'

// The ticket detail and every list response already carry `attachments`, so there is no list query.
export const attachmentKeys = {
	blobs: ['attachments', 'blob'] as const,
	blobsFor: (ticketId: number, id: number) => [...attachmentKeys.blobs, ticketId, id] as const,
	blob: (ticketId: number, id: number, size?: PreviewSize) => [...attachmentKeys.blobsFor(ticketId, id), size] as const,
}

export type PreviewSize = TicketAttachmentsPreviewData['query']['size']
export type AttachmentIdentity = Required<Pick<TicketAttachment, 'id' | 'ticket_id'>>

export async function attachmentBlob(attachment: AttachmentIdentity, size?: PreviewSize, signal?: AbortSignal) {
	const path = {
		ticket: attachment.ticket_id,
		attachment: attachment.id,
	}
	const {data} = size === undefined
		? await ticketAttachmentsDownload({
			path,
			parseAs: 'blob',
			signal,
		})
		: await ticketAttachmentsPreview({
			path,
			query: {size},
			parseAs: 'blob',
			signal,
		})
	return expectBlob(data, 'Attachment')
}

export function uploadAttachmentsMutationOptions(shouldNotify: () => boolean = () => true) {
	return contextMutationOptions({
		mutationFn: async ({ticketId, files}: {
			ticketId: number,
			files: File[],
		}) =>
			(await ticketAttachmentsUpload({
				path: {ticket: ticketId},
				body: {files},
			})).data,
		onSuccess: (result, {ticketId}, client) => {
			const uploaded = result.success ?? []
			mapTicketEverywhere(client, ticketId, ticket => ({
				...ticket,
				attachments: [
					...ticket.attachments.filter(item => !uploaded.some(attachment => attachment.id === item.id)),
					...uploaded,
				],
			}))
		},
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
		toastError: shouldNotify,
	})
}

export function deleteAttachmentMutationOptions() {
	return contextMutationOptions({
		mutationFn: async ({ticketId, id}: {
			ticketId: number,
			id: number,
		}) =>
			(await ticketAttachmentsDelete({path: {
				ticket: ticketId,
				attachment: id,
			}})).data,
		onSuccess: (_data, {ticketId, id}, client) => {
			mapTicketEverywhere(client, ticketId, ticket => ({
				...ticket,
				attachments: ticket.attachments.filter(a => a.id !== id),
				cover_image_attachment_id: ticket.cover_image_attachment_id === id ? 0 : ticket.cover_image_attachment_id,
			}))
			client.removeQueries({queryKey: attachmentKeys.blobsFor(ticketId, id)})
		},
		onSettled: ({ticketId}, client) => invalidateTicketMembership(client, ticketId),
		successMessage: () => i18n.global.t('ticket.attachment.deleteSuccess'),
	})
}

export function useUploadAttachmentsMutation(shouldNotify?: () => boolean) {
	return useMutation(uploadAttachmentsMutationOptions(shouldNotify))
}

export function useDeleteAttachmentMutation() {
	return useMutation(deleteAttachmentMutationOptions())
}

"use client";

import { useEffect, useId, useRef, useState } from "react";
import type { ReactNode } from "react";
import { Box, Button, Dialog, HStack, Text } from "@chakra-ui/react";
import { LuInfo, LuTriangleAlert } from "react-icons/lu";
import { clearDefaultRole, setDefaultRole } from "@/apis";
import { DefaultRoleNote } from "@/components/DefaultRoleNote";
import { AURORA_CTA_STYLE, GHOST_DIALOG_BUTTON_PROPS } from "@/consts/styles";
import type { PermissionItem } from "@/types";
import { groupPermissionsByResource, toRequestFailure } from "@/utils";
import type { RequestFailure } from "@/utils";

export type DefaultRoleAction = "set" | "clear";

interface DefaultRoleDialogProps {
	open: boolean;
	action: DefaultRoleAction;
	roleId: string;
	roleCode: string;
	appCode: string;
	/** Code of another role that currently is the default and would be replaced. */
	replacedCode: string | null;
	/** SAVED permissions of the role, never an unsaved draft. */
	permissions: PermissionItem[];
	onOpenChange: (open: boolean) => void;
	onSaved: () => void;
	/** The save failed; the dialog stays open while the page reloads its roles. */
	onFailed: () => void;
}

const failureText = ({ status, message }: RequestFailure) => {
	if (status === null) return "The server didn’t respond. Check your connection and try again.";
	return message || `Request failed (${status}).`;
};

/**
 * Set / replace / remove confirmation for an app's default role. The request
 * runs with the dialog open and cannot be dismissed meanwhile; a failure stays
 * inline with a retry. Mount it with a fresh `key` per open.
 */
export const DefaultRoleDialog = ({
	open,
	action,
	roleId,
	roleCode,
	appCode,
	replacedCode,
	permissions,
	onOpenChange,
	onSaved,
	onFailed,
}: DefaultRoleDialogProps) => {
	const cancelRef = useRef<HTMLButtonElement>(null);
	const confirmRef = useRef<HTMLButtonElement>(null);
	const captionId = useId();
	const [saving, setSaving] = useState(false);
	const [failure, setFailure] = useState<RequestFailure | null>(null);

	// the buttons were disabled while saving, so focus has to be put back
	useEffect(() => {
		if (failure) confirmRef.current?.focus();
	}, [failure]);

	const handleConfirm = async () => {
		setSaving(true);
		setFailure(null);
		try {
			if (action === "set") await setDefaultRole(roleId);
			else await clearDefaultRole(roleId);
		} catch (error: unknown) {
			setFailure(toRequestFailure(error));
			setSaving(false);
			onFailed();
			return;
		}
		setSaving(false);
		onSaved();
	};

	let title: string;
	let confirmLabel: string;
	let body: ReactNode;
	if (action === "set") {
		title = `${replacedCode ? "Replace" : "Set"} default role for ${appCode}`;
		confirmLabel = replacedCode ? "Replace default" : "Set as default";
		body = (
			<>
				<Text>
					{replacedCode ? (
						<>
							<b>{roleCode}</b> replaces <b>{replacedCode}</b> as the default role.
						</>
					) : (
						<>
							<b>{roleCode}</b> becomes the default role.
						</>
					)}{" "}
					New users get it when they accept an invitation, unless the invitation gives them another role in this app.
				</Text>
				{permissions.length > 0 ? (
					<Box>
						<Text id={captionId} mb="2" fontSize="13px" fontWeight="medium">
							New users will get {permissions.length.toLocaleString()} permission{permissions.length === 1 ? "" : "s"}
						</Text>
						<Box
							as="dl"
							tabIndex={0}
							aria-labelledby={captionId}
							maxH="184px"
							overflowY="auto"
							borderYWidth="1px"
							borderColor="border"
							_focusVisible={{ outline: "2px solid", outlineColor: "aurora.cyan", outlineOffset: "2px" }}
						>
							{groupPermissionsByResource(permissions).map(({ resource, actions }, index) => (
								<Box
									key={resource}
									display="grid"
									gridTemplateColumns="minmax(0,130px) minmax(0,1fr)"
									gap="3"
									py="2"
									fontSize="13px"
									borderTopWidth={index > 0 ? "1px" : "0"}
									borderColor="border"
								>
									<Box as="dt" color="fg.muted">
										{resource}
									</Box>
									<Box as="dd" m="0" color="fg">
										{actions.join(", ")}
									</Box>
								</Box>
							))}
						</Box>
					</Box>
				) : (
					<DefaultRoleNote tone="amber" icon={<LuTriangleAlert size={14} />}>
						<b>This role has no permissions.</b> As the default it gives new users no access. You can add permissions before or after.
					</DefaultRoleNote>
				)}
				<DefaultRoleNote tone="neutral" icon={<LuInfo size={14} />}>
					Existing users are not changed. Invitations already sent but not yet accepted are included.
				</DefaultRoleNote>
			</>
		);
	} else {
		title = `Remove default role for ${appCode}`;
		confirmLabel = "Remove default";
		body = (
			<>
				<Text>
					<b>{appCode}</b> will have no default role. New users will get no role here unless their invitation includes one.
				</Text>
				<DefaultRoleNote tone="neutral" icon={<LuInfo size={14} />}>
					Existing users keep <b>{roleCode}</b>. The role itself is not deleted.
				</DefaultRoleNote>
			</>
		);
	}

	return (
		<Dialog.Root
			open={open}
			onOpenChange={(details) => {
				if (!saving) onOpenChange(details.open);
			}}
			placement="center"
			closeOnInteractOutside={!saving}
			closeOnEscape={!saving}
			initialFocusEl={() => cancelRef.current}
		>
			<Dialog.Backdrop bg="rgba(4,4,14,0.70)" css={{ backdropFilter: "blur(10px)", WebkitBackdropFilter: "blur(10px)" }} />
			<Dialog.Positioner>
				<Dialog.Content
					w="480px"
					maxW="92vw"
					borderRadius="20px"
					borderWidth="1px"
					borderColor="border.strong"
					bg="linear-gradient(180deg, rgba(18,18,46,0.97), rgba(11,11,35,0.98))"
					color="fg"
					boxShadow="glassPop"
					overflow="hidden"
				>
					<Dialog.Header px="5" py="4" borderBottomWidth="1px" borderColor="border">
						<Dialog.Title fontSize="15px" fontWeight="semibold" minW="0" overflowWrap="anywhere">
							{title}
						</Dialog.Title>
					</Dialog.Header>
					<Dialog.Body
						p="5"
						display="grid"
						gridTemplateColumns="minmax(0,1fr)"
						gap="4"
						fontSize="sm"
						color="fg.subtle"
						overflowWrap="anywhere"
						css={{ "& b": { color: "var(--chakra-colors-fg)", fontWeight: 600 } }}
					>
						{body}
						{failure && (
							<DefaultRoleNote tone="danger" icon={<LuTriangleAlert size={14} />} alert>
								<b>Couldn’t save the default role.</b> {failureText(failure)}
							</DefaultRoleNote>
						)}
					</Dialog.Body>
					<HStack justify="flex-end" gap="2.5" px="5" py="4" borderTopWidth="1px" borderColor="border">
						<Button ref={cancelRef} {...GHOST_DIALOG_BUTTON_PROPS} disabled={saving} onClick={() => onOpenChange(false)}>
							Cancel
						</Button>
						<Button
							ref={confirmRef}
							h="11"
							px="4.5"
							borderRadius="glassSm"
							fontSize="sm"
							fontWeight="semibold"
							color="white"
							css={AURORA_CTA_STYLE}
							boxShadow="ctaGlow"
							_hover={{ boxShadow: "ctaGlowHi", backgroundPosition: "100% 100%" }}
							_focusVisible={{ outline: "2px solid", outlineColor: "aurora.cyan", outlineOffset: "2px" }}
							loading={saving}
							loadingText="Saving…"
							aria-busy={saving}
							onClick={() => void handleConfirm()}
						>
							{failure ? "Try again" : confirmLabel}
						</Button>
					</HStack>
				</Dialog.Content>
			</Dialog.Positioner>
		</Dialog.Root>
	);
};

"use client";

import type { ReactNode } from "react";
import { Box, HStack } from "@chakra-ui/react";

const NOTE_TONES = {
	neutral: { border: "border", bg: "bg.glass", color: "fg.muted", icon: "fg.muted" },
	amber: { border: "rgba(245,158,11,0.32)", bg: "rgba(245,158,11,0.08)", color: "fg.subtle", icon: "aurora.amber" },
	danger: { border: "rgba(248,113,113,0.38)", bg: "rgba(248,113,113,0.08)", color: "fg.subtle", icon: "danger" },
} as const;

interface DefaultRoleNoteProps {
	tone: keyof typeof NOTE_TONES;
	icon: ReactNode;
	children: ReactNode;
	/** Announces the note as soon as it appears (failed save). */
	alert?: boolean;
}

/** Inline callout of the default-role dialogs (mock .note / .notice / .fail). */
export const DefaultRoleNote = ({ tone, icon, children, alert }: DefaultRoleNoteProps) => {
	const style = NOTE_TONES[tone];
	return (
		<HStack
			role={alert ? "alert" : undefined}
			align="flex-start"
			gap="2"
			px="3.5"
			py="2.5"
			borderRadius="glassSm"
			borderWidth="1px"
			borderColor={style.border}
			bg={style.bg}
			color={style.color}
			fontSize="12px"
			lineHeight="1.5"
			css={{ "& b": { color: "var(--chakra-colors-fg)", fontWeight: 600 } }}
		>
			<Box flex="none" mt="2px" color={style.icon}>
				{icon}
			</Box>
			<Box minW="0" overflowWrap="anywhere">
				{children}
			</Box>
		</HStack>
	);
};

"use client";

import { useId } from "react";
import type { ReactNode } from "react";
import { Box, Button, Flex, HStack, Text } from "@chakra-ui/react";
import { LuLock, LuTriangleAlert } from "react-icons/lu";
import type { DefaultRoleBlock } from "@/utils";

interface DefaultRoleStripProps {
	appCode: string;
	/** Set when the control is unavailable; the strip then explains why. */
	block: DefaultRoleBlock | null;
	isDefault: boolean;
	/** Code of the app's current default role, null when the app has none. */
	currentDefaultCode: string | null;
	hasPermissions: boolean;
	onSet: () => void;
	onClear: () => void;
}

/**
 * Default-role row between the role header and the tabs (mock .strip). It shows
 * for every role, and every reason is visible text rather than a tooltip.
 */
export const DefaultRoleStrip = ({
	appCode,
	block,
	isDefault,
	currentDefaultCode,
	hasPermissions,
	onSet,
	onClear,
}: DefaultRoleStripProps) => {
	const descriptionId = useId();

	let title: string;
	let description: ReactNode;
	if (block?.reason === "system_app") {
		title = "Can’t be a default role";
		description = "isme is a system-managed app. Its roles are only given explicitly, in an invitation or by an admin.";
	} else if (block?.reason === "admin_role") {
		title = "Can’t be a default role";
		description = (
			<>
				The admin role of <b>{appCode}</b> is only given explicitly, in an invitation or by an admin.
			</>
		);
	} else if (isDefault) {
		title = "Default role for new users";
		description = (
			<>
				New users get this role in <b>{appCode}</b> when they accept an invitation, unless the invitation gives them another role here.
			</>
		);
	} else {
		title = "Not the default role";
		description = currentDefaultCode ? (
			<>
				New users currently get <b>{currentDefaultCode}</b> in <b>{appCode}</b>.
			</>
		) : (
			<>
				<b>{appCode}</b> has no default. New users get no role here unless their invitation includes one.
			</>
		);
	}

	let reason: { icon: ReactNode; text: string } | null = null;
	if (block?.reason === "missing_permission") {
		reason = {
			icon: <LuLock size={13} />,
			text: `You don’t have permission to change the default role. Missing: ${block.missing.join(" and ")}.`,
		};
	} else if (!block && isDefault && !hasPermissions) {
		reason = { icon: <LuTriangleAlert size={13} />, text: "This role has no permissions, so it gives new users no access." };
	}

	const disabled = block !== null;

	return (
		<Flex
			as="section"
			aria-label="Default role"
			direction={{ base: "column", md: "row" }}
			align={{ base: "stretch", md: "center" }}
			justify="space-between"
			gap={{ base: "3", md: "5" }}
			px="5"
			py="3.5"
			borderBottomWidth="1px"
			borderColor="border"
			bg="rgba(7,7,26,0.35)"
		>
			<Box id={descriptionId} minW="0" maxW="72ch" overflowWrap="anywhere">
				<Text fontSize="13px" fontWeight="semibold" color="fg">
					{title}
				</Text>
				<Text fontSize="13px" color="fg.muted" mt="2px" css={{ "& b": { color: "var(--chakra-colors-fg-subtle)", fontWeight: 600 } }}>
					{description}
				</Text>
				{reason && (
					<HStack align="flex-start" gap="7px" mt="1.5" fontSize="12px" color="aurora.amber">
						<Box flex="none" mt="2px">
							{reason.icon}
						</Box>
						<Text as="span">{reason.text}</Text>
					</HStack>
				)}
			</Box>
			<Button
				variant="outline"
				flex="none"
				h={{ base: "11", md: "34px" }}
				px="3"
				borderRadius="10px"
				borderColor="border.strong"
				bg="bg.glass"
				fontSize="13px"
				fontWeight="semibold"
				color="fg"
				_hover={{ bg: "bg.glassHi", borderColor: "rgba(255,255,255,0.28)" }}
				_focusVisible={{ outline: "2px solid", outlineColor: "aurora.cyan", outlineOffset: "2px" }}
				aria-describedby={descriptionId}
				disabled={disabled}
				onClick={isDefault ? onClear : onSet}
			>
				{disabled && <LuLock size={13} />}
				{isDefault ? "Remove default" : "Set as default"}
			</Button>
		</Flex>
	);
};

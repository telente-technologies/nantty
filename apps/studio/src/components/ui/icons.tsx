import {
  ArrowLeftIcon as PhArrowLeft, BellIcon as PhBell, BroadcastIcon, CrownSimpleIcon, FilmStripIcon, UserGearIcon, UsersThreeIcon, WalletIcon as PhWallet, CaretDownIcon, CaretLeftIcon, CaretRightIcon, ChatCircleIcon, CheckIcon as PhCheck,
  CodeIcon as PhCode, CompassIcon as PhCompass, CopyIcon as PhCopy, CreditCardIcon as PhCreditCard, DotsThreeIcon, EnvelopeIcon, EyeIcon as PhEye, FunnelSimpleIcon, GearIcon,
  HeartIcon as PhHeart, HouseIcon, ImageIcon as PhImage, LockIcon as PhLock, MagnifyingGlassIcon, MapPinIcon as PhMapPin,
  PackageIcon as PhPackage, PhoneIcon as PhPhone, PlusIcon as PhPlus, ShareNetworkIcon, ShoppingCartIcon, SignOutIcon, StarIcon as PhStar,
  StorefrontIcon, TagIcon as PhTag, TrashIcon as PhTrash, UserIcon as PhUser, WarningIcon as PhWarning, XIcon,
  ArrowBendUpLeftIcon, ArrowSquareOutIcon, CalendarBlankIcon, CaretUpDownIcon, CellSignalHighIcon, CellSignalLowIcon, CellSignalMediumIcon, CellSignalXIcon, ChartLineUpIcon,
  ChatsCircleIcon, ClockIcon as PhClock, EyeSlashIcon, ListIcon, MicrophoneIcon, MicrophoneSlashIcon, MonitorIcon, PlayIcon as PhPlay, PushPinIcon, QuestionIcon,
  VideoCameraIcon, VideoCameraSlashIcon, StopIcon,
} from "@phosphor-icons/react/dist/ssr";
import type { Icon, IconProps as PhosphorIconProps } from "@phosphor-icons/react";

export type IconProps = Omit<PhosphorIconProps, "children" | "ref">;

function createIcon(PhosphorIcon: Icon) {
  return function AppGlyph({ size = 22, ...rest }: IconProps) {
    return <PhosphorIcon size={size} aria-hidden="true" focusable="false" {...rest} />;
  };
}

export const HomeIcon = createIcon(HouseIcon);
export const CompassIcon = createIcon(PhCompass);
export const CartIcon = createIcon(ShoppingCartIcon);
export const ChatIcon = createIcon(ChatCircleIcon);
export const UserIcon = createIcon(PhUser);
export const BellIcon = createIcon(PhBell);
export const SearchIcon = createIcon(MagnifyingGlassIcon);
export const HeartIcon = createIcon(PhHeart);
export const StarIcon = createIcon(PhStar);
export const ChevronRightIcon = createIcon(CaretRightIcon);
export const ChevronLeftIcon = createIcon(CaretLeftIcon);
export const ChevronDownIcon = createIcon(CaretDownIcon);
export const ArrowLeftIcon = createIcon(PhArrowLeft);
export const PlusIcon = createIcon(PhPlus);
export const CloseIcon = createIcon(XIcon);
export const StopIconGlyph = createIcon(StopIcon);
export const ShareIcon = createIcon(ShareNetworkIcon);
export const MoreIcon = createIcon(DotsThreeIcon);
export const CheckIcon = createIcon(PhCheck);
export const TrashIcon = createIcon(PhTrash);
export const WarningIcon = createIcon(PhWarning);
export const StoreIcon = createIcon(StorefrontIcon);
export const PackageIcon = createIcon(PhPackage);
export const SettingsIcon = createIcon(GearIcon);
export const LogOutIcon = createIcon(SignOutIcon);
export const FilterIcon = createIcon(FunnelSimpleIcon);
export const CreditCardIcon = createIcon(PhCreditCard);
export const MapPinIcon = createIcon(PhMapPin);
export const ImageIcon = createIcon(PhImage);
export const EyeIcon = createIcon(PhEye);
export const LockIcon = createIcon(PhLock);
export const MailIcon = createIcon(EnvelopeIcon);
export const PhoneIcon = createIcon(PhPhone);
export const TagIcon = createIcon(PhTag);
export const CodeIcon = createIcon(PhCode);
export const CopyIcon = createIcon(PhCopy);
export const LiveIcon = createIcon(BroadcastIcon);
export const ContentIcon = createIcon(FilmStripIcon);
export const WalletIcon = createIcon(PhWallet);
export const AudienceIcon = createIcon(UsersThreeIcon);
export const SubscribersIcon = createIcon(CrownSimpleIcon);
export const AccountIcon = createIcon(UserGearIcon);
export const AnalyticsIcon = createIcon(ChartLineUpIcon);
export const CommentsIcon = createIcon(ChatsCircleIcon);
export const HelpIcon = createIcon(QuestionIcon);
export const ExternalLinkIcon = createIcon(ArrowSquareOutIcon);
export const MenuIcon = createIcon(ListIcon);
export const ExpandIcon = createIcon(CaretUpDownIcon);
export const CameraIcon = createIcon(VideoCameraIcon);
export const CameraOffIcon = createIcon(VideoCameraSlashIcon);
export const MicIcon = createIcon(MicrophoneIcon);
export const MicOffIcon = createIcon(MicrophoneSlashIcon);
export const ScreenShareIcon = createIcon(MonitorIcon);
export const CalendarIcon = createIcon(CalendarBlankIcon);
export const ClockIcon = createIcon(PhClock);
export const PlayIcon = createIcon(PhPlay);
export const PinIcon = createIcon(PushPinIcon);
export const HideIcon = createIcon(EyeSlashIcon);
export const ReplyIcon = createIcon(ArrowBendUpLeftIcon);
export const SignalStrongIcon = createIcon(CellSignalHighIcon);
export const SignalFairIcon = createIcon(CellSignalMediumIcon);
export const SignalWeakIcon = createIcon(CellSignalLowIcon);
export const SignalLostIcon = createIcon(CellSignalXIcon);

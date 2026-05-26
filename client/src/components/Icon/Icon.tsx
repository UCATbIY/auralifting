import currencyIcon from "@/assets/icons/currency.svg?raw";
import shopIcon from "@/assets/icons/shop.svg?raw";
import communityIcon from "@/assets/icons/community.svg?raw";
import homeIcon from "@/assets/icons/home.svg?raw";
import workoutIcon from "@/assets/icons/workout.svg?raw";
import contactsIcon from "@/assets/icons/contacts.svg?raw";
import nutritionIcon from "@/assets/icons/nutrition.svg?raw";
import profileIcon from "@/assets/icons/profile.svg?raw";
const icons: Record<string, string> = {
  currency: currencyIcon,
  shop: shopIcon,
  home: homeIcon,
  community: communityIcon,
  workout: workoutIcon,
  contacts: contactsIcon,
  nutrition: nutritionIcon,
  profile: profileIcon,
};

interface IconProps {
  name:
    | "community"
    | "currency"
    | "shop"
    | "home"
    | "workout"
    | "contacts"
    | "nutrition"
    | "profile";
  color?: string;
}

const Icon = ({ name }: IconProps) => {
  const targetColor = "var(--color-icon)";
  let svg = icons[name];

  svg = svg.replace(/fill\s*=\s*["'][^"']*["']/gi, `fill="${targetColor}"`);

  return (
    <span
      dangerouslySetInnerHTML={{ __html: svg }}
      style={{ display: "inline-flex" }}
    />
  );
};

export default Icon;

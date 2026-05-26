import "./StatsItem.scss";
interface Props {
  title: string;
  content: string;
}
function StatsItem({ title, content }: Props) {
  return (
    <div className="stats">
      <div className="stats-label">{title}</div>
      <div className="stats-meaning">{content}</div>
    </div>
  );
}
export default StatsItem;

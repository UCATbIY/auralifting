import "./ActivityGrid.scss";
interface Props {
  title: string;
  activity: boolean[];
}
function ActivityGrid({ title, activity }: Props) {
  return (
    <div className="activity">
      <h3 className="activity-title">{title}</h3>
      <ul className="activity-list">
        <li className="activity-item">пн</li>
        <li className="activity-item">вт</li>
        <li className="activity-item">ср</li>
        <li className="activity-item">чт</li>
        <li className="activity-item">пн</li>
        <li className="activity-item">сб</li>
        <li className="activity-item">вс</li>
      </ul>
      <ul className="activity-list">
        {activity.map((isActive, index) => (
          <li
            key={index}
            className={`activity-item ${isActive ? "activity-item--active" : "activity-item--inactive"}`}
          >
            {isActive ? "✔︎" : "✖"}
          </li>
        ))}
      </ul>
    </div>
  );
}
export default ActivityGrid;

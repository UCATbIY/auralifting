import "./UserInfo.scss";
interface Props {
  name: string;
  mail: string;
}
function UserInfo({ name, mail }: Props) {
  return (
    <div className="user">
      <div className="user-avatar">{name.charAt(0).toUpperCase()}</div>
      <div className="user-info">
        <span className="user-name">{name}</span>
        <span className="user-mail">{mail}</span>
      </div>
    </div>
  );
}
export default UserInfo;

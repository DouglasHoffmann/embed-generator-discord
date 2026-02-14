import { shallow } from "zustand/shallow";
import { useCurrentMessageStore } from "../state/message";
import Collapsable from "./Collapsable";
import {
  ChevronDownIcon,
  ChevronUpIcon,
  DocumentDuplicateIcon,
  TrashIcon,
} from "@heroicons/react/20/solid";
import CheckBox from "./CheckBox";

interface Props {
  rootIndex: number;
  rootId: number;
}

export default function EditorComponentCheckbox({ rootIndex, rootId }: Props) {
  const componentCount = useCurrentMessageStore(
    (state) => state.components.length
  );

  const component = useCurrentMessageStore(
    (state) => state.components[rootIndex]
  );
  const updateComponent = useCurrentMessageStore(
    (state) => state.updateComponent
  );

  const [moveUp, moveDown, duplicate, remove] = useCurrentMessageStore(
    (state) => [
      state.moveComponentUp,
      state.moveComponentDown,
      state.duplicateComponent,
      state.deleteComponent,
    ],
    shallow
  );

  if (!component || component.type !== 23) {
    return null;
  }

  return (
    <div className="p-3 border-2 border-dark-6 rounded-md bg-dark-3 shadow">
      <Collapsable
        id={`components.${rootId}`}
        validationPathPrefix={`components.${rootIndex}`}
        title={`Checkbox`}
        buttons={
          <div className="flex-none text-gray-300 flex items-center space-x-2">
            {rootIndex > 0 && (
              <ChevronUpIcon
                className="h-6 w-6 flex-none"
                role="button"
                onClick={() => moveUp(rootIndex)}
              />
            )}
            {rootIndex < componentCount - 1 && (
              <ChevronDownIcon
                className="h-6 w-6 flex-none"
                role="button"
                onClick={() => moveDown(rootIndex)}
              />
            )}
            {componentCount < 40 && (
              <DocumentDuplicateIcon
                className="h-5 w-5 flex-none"
                role="button"
                onClick={() => duplicate(rootIndex)}
              />
            )}
            <TrashIcon
              className="h-5 w-5 flex-none"
              role="button"
              onClick={() => remove(rootIndex)}
            />
          </div>
        }
      >
        <div className="space-y-4">
          <div className="flex items-center space-x-2">
            <CheckBox
              checked={(component as any).default}
              onChange={(v) => updateComponent(rootIndex, { default: v })}
            />
            <div className="text-gray-300">Checked by default</div>
          </div>
        </div>
      </Collapsable>
    </div>
  );
}

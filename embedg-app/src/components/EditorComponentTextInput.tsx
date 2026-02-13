import { shallow } from "zustand/shallow";
import { useCurrentMessageStore } from "../state/message";
import Collapsable from "./Collapsable";
import {
  ChevronDownIcon,
  ChevronUpIcon,
  DocumentDuplicateIcon,
  TrashIcon,
} from "@heroicons/react/20/solid";
import EditorInput from "./EditorInput";
import CheckBox from "./CheckBox";

interface Props {
  rootIndex: number;
  rootId: number;
}

export default function EditorComponentTextInput({
  rootIndex,
  rootId,
}: Props) {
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

  if (!component || component.type !== 4) {
    return null;
  }

  return (
    <div className="p-3 border-2 border-dark-6 rounded-md bg-dark-3 shadow">
      <Collapsable
        id={`components.${rootId}`}
        validationPathPrefix={`components.${rootIndex}`}
        title={`Text Input`}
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
          <div className="flex-none">
            <div className="mb-1.5 flex">
              <div className="uppercase text-gray-300 text-sm font-medium">
                Style
              </div>
            </div>
            <select
              className="bg-dark-2 rounded p-2 w-full no-ring font-light cursor-pointer text-white"
              value={(component as any).style}
              onChange={(v) =>
                updateComponent(rootIndex, { style: parseInt(v.target.value) })
              }
            >
              <option value={1}>Short</option>
              <option value={2}>Paragraph</option>
            </select>
          </div>
          <EditorInput
            label="Label (Deprecated)"
            type="text"
            value={(component as any).label || ""}
            onChange={(v) => updateComponent(rootIndex, { label: v })}
            maxLength={45}
          />
          <EditorInput
            label="Placeholder"
            type="text"
            value={(component as any).placeholder || ""}
            onChange={(v) => updateComponent(rootIndex, { placeholder: v })}
            maxLength={100}
          />
          <EditorInput
            label="Default Value"
            type="text"
            value={(component as any).value || ""}
            onChange={(v) => updateComponent(rootIndex, { value: v })}
            maxLength={4000}
          />
          <div className="flex items-center space-x-2">
            <CheckBox
              checked={(component as any).required}
              onChange={(v) => updateComponent(rootIndex, { required: v })}
            />
            <div className="text-gray-300">Required</div>
          </div>
        </div>
      </Collapsable>
    </div>
  );
}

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

interface Props {
  rootIndex: number;
  rootId: number;
}

export default function EditorComponentLabel({ rootIndex, rootId }: Props) {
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

  if (!component || component.type !== 18) {
    return null;
  }

  return (
    <div className="p-3 border-2 border-dark-6 rounded-md bg-dark-3 shadow">
      <Collapsable
        id={`components.${rootId}`}
        validationPathPrefix={`components.${rootIndex}`}
        title={`Label Component`}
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
          <EditorInput
            label="Label"
            type="text"
            value={(component as any).label}
            onChange={(v) => updateComponent(rootIndex, { label: v })}
            maxLength={45}
          />
          <EditorInput
            label="Description"
            type="text"
            value={(component as any).description || ""}
            onChange={(v) => updateComponent(rootIndex, { description: v })}
            maxLength={100}
          />
          <div className="p-3 border border-dark-5 rounded bg-dark-4">
            <div className="text-sm font-bold text-gray-400 mb-2 uppercase">
              Inner Component
            </div>
            <div className="text-gray-300">
              Type: {(component as any).component?.type}
            </div>
          </div>
        </div>
      </Collapsable>
    </div>
  );
}
